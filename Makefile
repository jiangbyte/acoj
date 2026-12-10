# acoj 常用命令
ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GOPROXY ?= https://goproxy.cn,direct
export GOPROXY

SYSTEM_DIR := $(ROOT)/service/system/api
PORTAL_DIR := $(ROOT)/service/portal/api
GOCTL      ?= $(shell go env GOPATH)/bin/goctl

WEB_DIR := $(ROOT)/web/admin
PORTAL_WEB_DIR := $(ROOT)/web/portal

LIGHT_SANDBOX_DIR ?= /home/jiang/workspace/projects/mine/light-sandbox
LIGHT_SIMILARITY_DIR ?= /home/jiang/workspace/projects/mine/light-similarity
OJ_CASES_HOST ?= $(ROOT)/data/acoj/cases
OJ_OUTPUTS_HOST ?= $(ROOT)/data/acoj/outputs
SIMILARITY_OUTPUTS_HOST ?= $(ROOT)/data/acoj/similarity-outputs
SANDBOX_CTR ?= light-sandbox-acoj
SIMILARITY_CTR ?= light-similarity-acoj

.PHONY: help tidy build test test-storage test-integration \
	run-system run-portal \
	sandbox-image run-sandbox stop-sandbox \
	similarity-image run-similarity stop-similarity \
	smoke-system smoke-system-sec e2e-admin-full e2e-portal-full \
	init-sql init-submodule gen-system-api gen-portal-api \
	web-install web-dev web-build portal-web-install portal-web-dev

help: ## 显示可用目标
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

tidy: ## go mod tidy
	cd $(ROOT) && go mod tidy

build: ## 编译 system / portal / common
	cd $(ROOT) && go build ./common/... ./service/system/... ./service/portal/...

test: ## 跑全仓 go test
	cd $(ROOT) && go test ./...

test-storage: ## 只跑 common/storage 单测
	cd $(ROOT) && go test ./common/storage/ -count=1

test-integration: ## 需要 TEST_MYSQL_DSN（先执行 make init-sql）；跑 MySQL 集成测试
	cd $(ROOT) && go test -tags=integration ./common/auditoutbox ./service/system/api/internal/model/user

run-system: ## 启动 system（:8888，运营管理端）
	cd $(ROOT) && go run ./service/system/api -f service/system/api/etc/system.yaml

run-portal: ## 启动 portal（:8890，用户业务侧，含 OJ 判题 worker）
	cd $(ROOT) && go run ./service/portal/api -f service/portal/api/etc/portal.yaml

sandbox-image: ## 从 light-sandbox 构建本地镜像
	docker build -f $(LIGHT_SANDBOX_DIR)/Dockerfile -t light-sandbox:local $(LIGHT_SANDBOX_DIR)

# 命名容器、--restart=no：不随 Docker/开机自启；需用时 make run-sandbox
run-sandbox: ## 重建并启动 light-sandbox（:18888，挂载 cases/outputs）
	mkdir -p $(OJ_CASES_HOST) $(OJ_OUTPUTS_HOST)
	-docker rm -f $(SANDBOX_CTR) >/dev/null 2>&1
	docker run -d --name $(SANDBOX_CTR) --restart=no \
		--privileged --cgroupns=host \
		-p 18888:8888 \
		-v $(OJ_CASES_HOST):/var/tmp/light-sandbox/cases \
		-v $(OJ_OUTPUTS_HOST):/var/tmp/light-sandbox/outputs \
		light-sandbox:local

stop-sandbox: ## 停止并删除 light-sandbox 容器
	-docker rm -f $(SANDBOX_CTR)

similarity-image: ## 从 light-similarity 构建本地镜像
	docker build -f $(LIGHT_SIMILARITY_DIR)/Dockerfile -t light-similarity:local $(LIGHT_SIMILARITY_DIR)

# 宿主机 :8892→容器 :8890，对齐 system.yaml Similarity.BaseURL；不随开机自启
run-similarity: ## 重建并启动 light-similarity（HTTP :8892）
	mkdir -p $(SIMILARITY_OUTPUTS_HOST)
	-docker rm -f $(SIMILARITY_CTR) >/dev/null 2>&1
	docker run -d --name $(SIMILARITY_CTR) --restart=no \
		-p 8892:8890 -p 8891:8891 \
		-v $(SIMILARITY_OUTPUTS_HOST):/var/tmp/light-similarity/outputs \
		light-similarity:local

stop-similarity: ## 停止并删除 light-similarity 容器
	-docker rm -f $(SIMILARITY_CTR)

smoke-system: ## system HTTP 冒烟（需已启动 system + MySQL/Redis）
	bash $(ROOT)/scripts/smoke_system_http.sh

smoke-system-sec: ## system 安全用例
	bash $(ROOT)/scripts/sec_system_http.sh

e2e-admin-full: ## 管理端接口全量 E2E（需已启动 system + MySQL/Redis；可选 E2E_SECTION=file）
	bash $(ROOT)/scripts/e2e_admin_full.sh

e2e-portal-full: ## 门户接口全量 E2E（需已启动 system+portal + MySQL/Redis）
	bash $(ROOT)/scripts/e2e_portal_full.sh

init-sql: ## 用唯一初始化脚本重建 acoj_gozero 数据库（默认 docker mysql 容器名 mysql）
	docker exec -i mysql mysql -uroot -p'infra123!' --default-character-set=utf8mb4 < $(ROOT)/deploy/sql/acoj_init_auto_increment.sql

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
