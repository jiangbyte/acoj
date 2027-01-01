# acoj 常用命令
ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GOPROXY ?= https://goproxy.cn,direct
export GOPROXY

SYSTEM_DIR := $(ROOT)/service/system/api
PORTAL_DIR := $(ROOT)/service/portal/api
GOCTL      ?= $(shell go env GOPATH)/bin/goctl

WEB_DIR := $(ROOT)/web/admin
PORTAL_WEB_DIR := $(ROOT)/web/portal

.PHONY: help tidy build test test-storage test-integration \
	run-system run-portal \
	compose-up compose-check compose-build compose-dev-up compose-down compose-workers-up compose-workers-down \

smoke-system: ## system HTTP 冒烟（需已启动 system + PostgreSQL/Redis）
	bash $(ROOT)/scripts/smoke_system_http.sh

smoke-system-sec: ## system 安全用例
	bash $(ROOT)/scripts/sec_system_http.sh

e2e-admin-full: ## 管理端接口全量 E2E（需已启动 system + PostgreSQL/Redis；可选 E2E_SECTION=file）
	bash $(ROOT)/scripts/e2e_admin_full.sh

e2e-portal-full: ## 门户接口全量 E2E（需已启动 system+portal + PostgreSQL/Redis）
	bash $(ROOT)/scripts/e2e_portal_full.sh

e2e-runtime-config: ## 运行时配置热更新 E2E（需 system+portal+Mailpit；结束后恢复配置）
	bash $(ROOT)/scripts/e2e_runtime_config.sh

init-sql: ## 启动 System 并应用数据库迁移
	$(DEV_COMPOSE) --profile full up -d --wait system

init-submodule: ## 初始化 .cursorrules submodule
	cd $(ROOT) && git submodule update --init --recursive

gen-system-api: ## goctl 重新生成 system API（需本机 goctl）
	cd $(SYSTEM_DIR) && $(GOCTL) api go -api system.api -dir . --style go_zero

gen-portal-api: ## goctl 重新生成 portal API
	cd $(PORTAL_DIR) && $(GOCTL) api go -api portal.api -dir . --style go_zero

web-install: ## 安装 web/admin 依赖（pnpm）
	cd $(WEB_DIR) && pnpm install

web-dev: ## 启动管理端前端（:8081；/api/system→:8888）
	cd $(WEB_DIR) && pnpm run dev

web-build: ## 构建管理端前端
	cd $(WEB_DIR) && pnpm run build

portal-web-install: ## 安装 web/portal 依赖（pnpm）
	cd $(PORTAL_WEB_DIR) && pnpm install

portal-web-dev: ## 启动门户前端（:8082；/api/portal→:8890）
	cd $(PORTAL_WEB_DIR) && pnpm run dev

run-system: ## 启动 system :8888（仓库根启动，./data 命中根 data/）
	cd $(ROOT) && go run ./service/system/api -f service/system/api/etc/system.yaml

run-portal: ## 启动 portal :8890（仓库根启动，内置判题 worker）
	cd $(ROOT) && go run ./service/portal/api -f service/portal/api/etc/portal.yaml

compose-build: ## 从三个仓库重新构建应用镜像
	docker compose --profile full -f $(ROOT)/docker-compose.yml build

DOCKER_REG ?= registry.cn-beijing.aliyuncs.com/jiangbytecr
IMAGE_TAG ?= 0.1.0
export DOCKER_REG IMAGE_TAG

# 先复用相同版本的本地镜像，缺失时从当前源码构建。
define ensure_images
	@for service in $(1); do \
		docker image inspect "$(DOCKER_REG)/acojn-$$service:$(IMAGE_TAG)" >/dev/null 2>&1 || \
		docker compose --profile full -f $(ROOT)/docker-compose.yml build "$$(case $$service in sandbox|similarity) echo acoj-$$service;; *) echo $$service;; esac)" || exit 1; \
	done
endef

# The development override is enabled after the first local binary deployment.
DEV_COMPOSE := docker compose -f $(ROOT)/docker-compose.yml $(if $(wildcard $(ROOT)/data/acoj/dev-binaries/similarity),-f $(ROOT)/compose/dev-binaries.yml) $(if $(wildcard $(ROOT)/data/acoj/dev-binaries/web-ready),-f $(ROOT)/compose/dev-web.yml)

compose-up: ## 默认启动全栈
	$(call ensure_images,sandbox similarity system portal web-admin web-portal)
	$(DEV_COMPOSE) --profile full up -d --wait $(if $(wildcard $(ROOT)/data/acoj/dev-binaries/similarity),silo postgres redis etcd nats mailpit system portal web-admin web-portal acoj-sandbox acoj-similarity)

compose-dev-up: ## 仅启动基础设施、沙箱与查重
	$(call ensure_images,sandbox similarity)
	docker compose -f $(ROOT)/docker-compose.yml up -d --wait

compose-workers-up: ## 追加第二个 sandbox/similarity worker
	$(DEV_COMPOSE) --profile multi-worker up -d --wait acoj-sandbox-worker-2 acoj-similarity-worker-2

compose-workers-down: ## 停止额外的两个 worker
	$(DEV_COMPOSE) --profile multi-worker stop acoj-sandbox-worker-2 acoj-similarity-worker-2

compose-down: ## 停本项目开发栈（保留根目录 data/acoj 数据）
	$(DEV_COMPOSE) --profile full --profile multi-worker down


compose-check: ## 检查两个网站、API 和任务回传
	@for port in 8081 8082; do \
		curl -fsS "http://127.0.0.1:$$port/" >/dev/null && \
		curl -fsS "http://127.0.0.1:$$port/api/v1/auth/captcha" | grep -q 'captcha_id' || exit 1; \
	done
	cd $(ROOT) && go run ./scripts/protocol_probe -kind both -tasks 3 -sandbox-sleep 1s -similarity-lines 200

.PHONY: test-queue-integration
test-queue-integration: ## 验证判题租约、请求幂等与查重回传，需要测试库 DSN 和 Compose 工作服务
	@test -n "$$TEST_POSTGRES_DSN" || { echo "请设置独立测试库的 TEST_POSTGRES_DSN" >&2; exit 1; }
	go test -count=1 -tags=integration -run 'TestRecoverJudgeLeaseAndCommitOnce|TestSubmissionRequestUniqueness|TestSimilarityOutbox|TestSandboxOutbox' ./common/biz/oj/repo
	SIMILARITY_SUBMISSION_ROOT="$(ROOT)/data/acoj/similarity-submissions" go test -count=1 -run TestClientSubmitAndWait ./common/biz/similarity
	SIMILARITY_SUBMISSION_ROOT="$(ROOT)/data/acoj/similarity-submissions" go test -tags=integration -count=1 -v -run TestSimilarityReplay ./service/system/api/internal/logic/biz/oj/contest/similarity

.PHONY: test-s3 test-all test-workers test-web test-db test-takeover
test-s3: ## 使用独立临时 Silo 测试真实分片上传、下载及中断清理
	@set -eu; export SILO_TEST_PASSWORD=$$(openssl rand -hex 20); \
	stack="docker compose -p acoj-silo-test-$$$$ -f compose/test-silo.yml"; \
	trap '$$stack down -v' EXIT; \
	$$stack up -d --pull never; \
	export SILO_TEST_ENDPOINT="http://$$($$stack port silo 9000)"; \
	curl -fsS --retry 12 --retry-all-errors --retry-delay 1 "$$SILO_TEST_ENDPOINT/minio/health/live"; \
	go test -tags=integration -count=1 -v -run '^TestSiloMultipart$$' ./common/storage

test:
	cmp common/storage/workobjects/store.go ../acoj-sandbox/internal/workobjects/store.go
	go test -p 4 -count=1 ./...

test-workers:
	$(MAKE) -C ../acoj-sandbox test test-e2e
	$(MAKE) -C ../acoj-similarity test test-e2e

test-web:
	cd $(SYSTEM_DIR) && $(GOCTL) api validate -api system.api
	cd $(WEB_DIR) && pnpm exec vue-tsc --noEmit
	cd $(PORTAL_WEB_DIR) && pnpm exec vue-tsc --noEmit

test-db: ## 新建临时 PostgreSQL 库，重复迁移后验证任务链路
	@set -eu; db=acoj_queue_test_$$$$; \
	pg="docker compose exec -T postgres"; \
	$$pg createdb -U acoj "$$db"; \
	trap '$$pg dropdb -U acoj "$$db"' EXIT; \
	POSTGRES_DSN="postgres://acoj:acoj_dev@127.0.0.1:15432/$$db?sslmode=disable" go run ./scripts/migrate; \
	TEST_POSTGRES_DSN="postgres://acoj:acoj_dev@127.0.0.1:15432/$$db?sslmode=disable" $(MAKE) test-queue-integration

.NOTPARALLEL: test-all
test-all: test-business-takeover test-migrate test-takeover test test-workers test-web test-db test-s3 compose-check test-compose-multi test-ha test-patroni test-queue-race test-business

test-takeover: ## 切断持有未确认任务的 worker 连接，测量接管延迟
	cd ../acoj-sandbox && go test -count=1 -run '^TestWorkerTakeover$$' -v ./internal/queue
	cd ../acoj-similarity && go test -count=1 -run '^TestWorkerTakeover$$' -v ./internal/queue

.PHONY: test-compose-multi
test-compose-multi: ## 用额外的 worker 验证同机多实例，结束后恢复原状态
	@set -eu; stack="$(DEV_COMPOSE) --profile multi-worker"; added=""; \
	trap 'if [ -n "$$added" ]; then $$stack stop $$added; fi' EXIT; \
	for svc in acoj-sandbox-worker-2 acoj-similarity-worker-2; do \
		$$stack ps --status running --services | grep -qx "$$svc" || added="$$added $$svc"; \
	done; \
	if [ -n "$$added" ]; then $$stack up -d --wait --no-deps --no-build --pull never $$added; fi; \
	$(MAKE) compose-check test-db

.PHONY: test-ha
test-ha: ## 隔离环境中切断 PostgreSQL 主库与 JetStream 流领导节点，核对已确认的任务
	ACOJ_HA_TEST=1 go test -count=1 -tags=integration -run '^TestReplicatedOutbox$$' -v -timeout 180s ./scripts/protocol_probe

.PHONY: test-queue-race
test-queue-race: ## 检查并发发布、任务接管和消费者重连
	cd ../acoj-similarity && go test -race -count=1 ./pkg/resultfile ./internal/queue
	cd ../acoj-sandbox && go test -race -count=1 ./internal/queue

.PHONY: compose-dev-deploy test-business
compose-dev-deploy: ## 用本地 Compose 镜像部署当前 Go 源码
	@mkdir -p data/acoj/dev-binaries
	CGO_ENABLED=0 go build -o data/acoj/dev-binaries/system ./service/system/api
	CGO_ENABLED=0 go build -o data/acoj/dev-binaries/portal ./service/portal/api
	cd ../acoj-sandbox && CGO_ENABLED=0 go build -o ../acoj-main/data/acoj/dev-binaries/sandbox .
	cd ../acoj-similarity && CGO_ENABLED=0 go build -o ../acoj-main/data/acoj/dev-binaries/similarity .
	docker compose -f docker-compose.yml -f compose/dev-binaries.yml --profile full up -d --wait --no-deps --no-build --pull never --force-recreate silo system portal acoj-sandbox acoj-similarity

test-business: export SYS_URL = http://127.0.0.1:8081/api/v1
test-business: export POR_URL = http://127.0.0.1:8082/api/v1
test-business: ## 从 Compose 网关验证题库、判题、竞赛和查重
	bash scripts/e2e_oj_full.sh
	TEST_SIMILARITY_WORK=1 bash scripts/e2e_oj_contest.sh

.PHONY: compose-dev-web
compose-dev-web: ## 用现有 nginx 镜像部署工作区前端
	cd $(WEB_DIR) && pnpm build
	cd $(PORTAL_WEB_DIR) && pnpm build
	@touch data/acoj/dev-binaries/web-ready
	docker compose -f docker-compose.yml -f compose/dev-binaries.yml -f compose/dev-web.yml --profile full up -d --wait --no-deps --no-build --pull never web-admin web-portal

.PHONY: test-migrate
test-migrate: ## 验证全新库、已有开发库、并发启动及表注释覆盖
	@set -eu; pg="docker compose exec -T postgres"; \
	for variant in empty incomplete; do \
		db=acoj_migration_test_$${variant}_$$$$; \
		$$pg createdb -U acoj "$$db"; \
		trap '$$pg dropdb -U acoj --if-exists "$$db"' EXIT; \
		if [ "$$variant" = incomplete ]; then \
			$$pg psql -q -v ON_ERROR_STOP=1 -U acoj -d "$$db" -c "CREATE TABLE oj_submission (id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, user_id BIGINT NOT NULL DEFAULT 0, problem_id BIGINT NOT NULL DEFAULT 0, contest_id BIGINT NOT NULL DEFAULT 0, contest_problem_id BIGINT NOT NULL DEFAULT 0, language VARCHAR(16) NOT NULL DEFAULT '', submit_kind SMALLINT NOT NULL DEFAULT 0, source_code TEXT NOT NULL, source_public SMALLINT NOT NULL DEFAULT 0, status SMALLINT NOT NULL DEFAULT 0, verdict VARCHAR(32) NOT NULL DEFAULT 'Pending', time_ms INT NOT NULL DEFAULT 0, memory_kb INT NOT NULL DEFAULT 0, pass_count INT NOT NULL DEFAULT 0, total_count INT NOT NULL DEFAULT 0, judge_message VARCHAR(1000) NOT NULL DEFAULT '', created_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), updated_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)); INSERT INTO oj_submission (user_id, problem_id, source_code) VALUES (1, 1, 'int main(){}');"; \
		fi; \
		TEST_MIGRATION_DSN="postgres://acoj:acoj_dev@127.0.0.1:15432/$$db?sslmode=disable" go test -v -count=1 -tags=integration ./deploy/sql; \
		$$pg dropdb -U acoj "$$db"; \
		trap - EXIT; \
	done

.PHONY: ha-postgres-build ha-postgres-up ha-workers-up ha-apps-up
ha-postgres-build:
	docker build -t "$${ACOJ_PATRONI_IMAGE:?}" -f deploy/ha/patroni.Dockerfile deploy/ha

ha-postgres-up:
	docker compose -f deploy/ha/postgres.compose.yml up -d --no-build

ha-workers-up:
	docker compose -f deploy/ha/workers.compose.yml up -d

ha-apps-up:
	docker compose -f deploy/ha/apps.compose.yml up -d

.PHONY: test-patroni
test-patroni: ## 本机三实例自动切主，验证已确认任务和恢复后的同步写入
	@image="$${ACOJ_PATRONI_IMAGE:-acoj-patroni-validation}"; 	docker image inspect "$$image" >/dev/null 2>&1 || ACOJ_PATRONI_IMAGE="$$image" $(MAKE) ha-postgres-build
	ACOJ_TEST_PATRONI=1 ACOJ_PATRONI_IMAGE="$${ACOJ_PATRONI_IMAGE:-acoj-patroni-validation}" go test -tags=integration -run '^TestPatroniAutomaticPromotion$$' -count=1 -v -timeout 180s ./scripts/protocol_probe

.PHONY: test-business-takeover
test-business-takeover: ## 通过门户提交，暂停持有该任务的 Worker 并检查同任务接管和 AC
	@set -eu; stack="$(DEV_COMPOSE) --profile multi-worker"; \
	if $$stack ps --status running --services | grep -qx acoj-sandbox-worker-2; then added=0; \
	else added=1; $$stack up -d --wait --no-deps --no-build --pull never acoj-sandbox-worker-2; fi; \
	trap 'if [ "$$added" = 1 ]; then $$stack stop acoj-sandbox-worker-2; fi' EXIT; \
	SYS_URL=http://127.0.0.1:8081/api/v1 POR_URL=http://127.0.0.1:8082/api/v1 \
	TEST_WORKER_FAILOVER=1 bash scripts/e2e_oj_full.sh

.PHONY: ha-infra-up
ha-infra-up:
	docker compose -f deploy/ha/infrastructure.compose.yml up -d

.PHONY: test-host-failover
test-host-failover: ## 在指定测试集群用真实提交和查重请求验证整机故障
	ACOJ_TEST_HOST_FAILOVER=1 go test -tags=integration -run '^TestHostBusinessFailover$$' -count=1 -v -timeout 180s ./scripts/protocol_probe

.PHONY: compose-dev-system
compose-dev-system: ## 更新开发栈 System 二进制
	@mkdir -p data/acoj/dev-binaries
	CGO_ENABLED=0 go build -o data/acoj/dev-binaries/system ./service/system/api
	$(DEV_COMPOSE) --profile full up -d --wait --no-deps --no-build --pull never --force-recreate system

ACOJ_HA_ENV_FILE ?= deploy/ha/validation.env
.PHONY: validate-ha
validate-ha: ## 检查每种高可用 Compose 清单的环境变量和语法
	@set -eu; for file in deploy/ha/infrastructure.compose.yml deploy/ha/postgres.compose.yml deploy/ha/apps.compose.yml deploy/ha/workers.compose.yml; do \
		docker compose --env-file "$(ACOJ_HA_ENV_FILE)" -f "$$file" config --quiet; \
	done
