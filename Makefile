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
