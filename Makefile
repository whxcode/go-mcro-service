.DEFAULT_GOAL := help

# All commands are intended to be run from the repository root.
GO ?= go
GOFLAGS ?= -buildvcs=false

.PHONY: help run email getCapcha rpc web all dev

help:
	@echo "Usage:"
	@echo "  make run SERVICE=email      Start one service"
	@echo "  make email                  Start email service"
	@echo "  make getCapcha              Start getCapcha service"
	@echo "  make rpc                    Start rpc service"
	@echo "  make web                    Start web service"
	@echo "  make all                    Start services under service/"
	@echo "  make dev SERVICE=email      Start one service with Air hot reload"
	@echo ""
	@echo "Examples:"
	@echo "  make run SERVICE=rpc"
	@echo "  make all"

# Keep the working directory of every process inside its own module. This is
# important for web, which serves files from ./view.
email:
	$(GO) -C service/email run $(GOFLAGS) .

getCapcha:
	$(GO) -C service/getCapcha run $(GOFLAGS) .

rpc:
	$(GO) -C rpc run $(GOFLAGS) .

web:
	$(GO) -C web run $(GOFLAGS) .

run:
	@test -n "$(SERVICE)" || (echo "Usage: make run SERVICE=email|getCapcha|rpc|web"; exit 2)
	@case "$(SERVICE)" in \
		email|getCapcha|rpc|web) $(MAKE) --no-print-directory $(SERVICE) ;; \
		*) echo "Unknown service: $(SERVICE)"; echo "Available services: email, getCapcha, rpc, web"; exit 2 ;; \
	esac

# Start services under service/ in this terminal. Ctrl-C stops all child processes.
all:
	@pids=""; \
	trap 'test -z "$$pids" || kill $$pids 2>/dev/null || true' INT TERM EXIT; \
	$(MAKE) --no-print-directory email & pids="$$pids $$!"; \
	$(MAKE) --no-print-directory getCapcha & pids="$$pids $$!"; \
	wait

dev:
	@test -n "$(SERVICE)" || (echo "Usage: make dev SERVICE=email|getCapcha|rpc"; exit 2)
	@case "$(SERVICE)" in \
		email|getCapcha|rpc) $(MAKE) --no-print-directory -C service/$(SERVICE) dev ;; \
		web) echo "web does not have an Air target; use 'make web'"; exit 2 ;; \
		*) echo "Unknown service: $(SERVICE)"; echo "Available hot-reload services: email, getCapcha, rpc"; exit 2 ;; \
	esac
