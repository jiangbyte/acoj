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
	compose-up compose-down compose-workers-up compose-workers-down \

smoke-system: ## system HTTP 冒烟（需已启动 system + MySQL/Redis）
	bash $(ROOT)/scripts/smoke_system_http.sh

smoke-system-sec: ## system 安全用例
	bash $(ROOT)/scripts/sec_system_http.sh

e2e-admin-full: ## 管理端接口全量 E2E（需已启动 system + MySQL/Redis；可选 E2E_SECTION=file）
	bash $(ROOT)/scripts/e2e_admin_full.sh

e2e-portal-full: ## 门户接口全量 E2E（需已启动 system+portal + MySQL/Redis）
	bash $(ROOT)/scripts/e2e_portal_full.sh

init-sql: ## 用唯一初始化脚本重建本项目 acoj-mysql 数据库
	@docker compose -f $(ROOT)/docker-compose.yml up -d mysql
	@for i in $$(seq 1 60); do \
		if docker compose -f $(ROOT)/docker-compose.yml exec -T mysql mysqladmin ping -uroot -p'infra123!' --silent >/dev/null 2>&1; then break; fi; \
		if [ "$$i" -eq 60 ]; then echo "acoj-mysql 未就绪" >&2; exit 1; fi; \
		sleep 1; \
	done
	docker compose -f $(ROOT)/docker-compose.yml exec -T mysql mysql -uroot -p'infra123!' --default-character-set=utf8mb4 < $(ROOT)/deploy/sql/acoj_init_auto_increment.sql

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

compose-up: ## 起本项目独立开发栈（acoj-* 容器）
	docker compose -f $(ROOT)/docker-compose.yml up -d

compose-workers-up: ## 追加第二个 sandbox/similarity worker
	docker compose --profile multi-worker -f $(ROOT)/docker-compose.yml up -d light-sandbox-worker-2 light-similarity-worker-2

compose-workers-down: ## 停止额外的两个 worker
	docker compose --profile multi-worker -f $(ROOT)/docker-compose.yml stop light-sandbox-worker-2 light-similarity-worker-2

compose-down: ## 停本项目开发栈（保留根目录 data/acoj 数据）
	docker compose --profile multi-worker -f $(ROOT)/docker-compose.yml down
