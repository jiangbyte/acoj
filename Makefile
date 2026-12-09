# light-gozero 常用命令
ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GOPROXY ?= https://goproxy.cn,direct
export GOPROXY

SYSTEM_DIR := $(ROOT)/service/system/api
DEMO_DIR   := $(ROOT)/service/demoservice/api
PORTAL_DIR := $(ROOT)/service/portal/api
GOCTL      ?= $(shell go env GOPATH)/bin/goctl

WEB_DIR := $(ROOT)/web/admin
PORTAL_WEB_DIR := $(ROOT)/web/portal

.PHONY: help tidy build test test-storage test-integration \
	run-system run-demo run-demo-local run-portal \
	smoke-system smoke-system-sec smoke-demo smoke-demo-s3 e2e-admin-full e2e-portal-full \
	init-sql init-submodule gen-system-api gen-demo-api gen-portal-api \
	web-install web-dev web-build portal-web-install portal-web-dev

help: ## 显示可用目标
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

tidy: ## go mod tidy
	cd $(ROOT) && go mod tidy

build: ## 编译 system / demoservice / portal / common
	cd $(ROOT) && go build ./common/... ./service/system/... ./service/demoservice/... ./service/portal/...

test: ## 跑全仓 go test
	cd $(ROOT) && go test ./...

test-storage: ## 只跑 common/storage 单测
	cd $(ROOT) && go test ./common/storage/ -count=1

test-integration: ## 需要 TEST_MYSQL_DSN（先执行 make init-sql）；跑 MySQL 集成测试
	cd $(ROOT) && go test -tags=integration ./common/auditoutbox ./service/system/api/internal/model/user

run-system: ## 启动 system（:8888）
	cd $(SYSTEM_DIR) && go run . -f etc/system.yaml

run-demo: ## 启动 demoservice（当前 etc/demoservice.yaml，默认 s3）
	cd $(DEMO_DIR) && go run . -f etc/demoservice.yaml

run-demo-local: ## 启动 demoservice（local 存储）
	cd $(DEMO_DIR) && go run . -f etc/demoservice-local.yaml

run-portal: ## 启动 portal（:8890）
	cd $(PORTAL_DIR) && go run . -f etc/portal.yaml

smoke-system: ## system HTTP 冒烟（需已启动 system + MySQL/Redis）
	bash $(ROOT)/scripts/smoke_system_http.sh

smoke-system-sec: ## system 安全用例
	bash $(ROOT)/scripts/sec_system_http.sh

e2e-admin-full: ## 管理端接口全量 E2E（需已启动 system + MySQL/Redis；可选 E2E_SECTION=file）
	bash $(ROOT)/scripts/e2e_admin_full.sh

e2e-portal-full: ## 门户接口全量 E2E（需已启动 system+portal + MySQL/Redis）
	bash $(ROOT)/scripts/e2e_portal_full.sh

smoke-demo: ## demoservice 文件上传统一冒烟（随 yaml Provider）
	bash $(ROOT)/scripts/smoke_demoservice_file.sh

smoke-demo-s3: ## 同 smoke-demo（兼容入口）
	bash $(ROOT)/scripts/smoke_demoservice_file_s3.sh

init-sql: ## 用唯一初始化脚本重建数据库（默认 docker mysql 容器名 mysql）
	docker exec -i mysql mysql -uroot -p'infra123!' --default-character-set=utf8mb4 < $(ROOT)/deploy/sql/light_gozero_init_auto_increment.sql

init-submodule: ## 初始化 .cursorrules submodule
	cd $(ROOT) && git submodule update --init --recursive

gen-system-api: ## goctl 重新生成 system API（需本机 goctl）
	cd $(SYSTEM_DIR) && $(GOCTL) api go -api system.api -dir . --style go_zero

gen-demo-api: ## goctl 重新生成 demoservice API
	cd $(DEMO_DIR) && $(GOCTL) api go -api demoservice.api -dir . --style go_zero

gen-portal-api: ## goctl 重新生成 portal API
	cd $(PORTAL_DIR) && $(GOCTL) api go -api portal.api -dir . --style go_zero

web-install: ## 安装 web/admin 依赖（pnpm）
	cd $(WEB_DIR) && pnpm install

web-dev: ## 启动管理端前端（:8081；/api/system→:8888，/api/demo→:8889）
	cd $(WEB_DIR) && pnpm run dev

web-build: ## 构建管理端前端
	cd $(WEB_DIR) && pnpm run build

portal-web-install: ## 安装 web/portal 依赖（pnpm）
	cd $(PORTAL_WEB_DIR) && pnpm install

portal-web-dev: ## 启动门户前端（:8082；/api/portal→:8890）
	cd $(PORTAL_WEB_DIR) && pnpm run dev
