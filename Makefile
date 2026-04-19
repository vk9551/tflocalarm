.PHONY: build run test docker-up docker-down smoke-test \
        tf-apply tf-destroy \
        tf-01 tf-02 tf-03 tf-04 tf-05 tf-06 \
        tf-destroy-01 tf-destroy-02 tf-destroy-03 tf-destroy-04 tf-destroy-05 tf-destroy-06 \
        visualize open-ui

BINARY    := tflocalarm
TF_ARGS   := -auto-approve
# ARM_ENDPOINT routes all azurerm calls to the local emulator.
# Set it once in your shell: export ARM_ENDPOINT=http://localhost:8080
ARM_EP    ?= http://localhost:8080

# ── Topology visualizer ───────────────────────────────────────────────────────
ENV       ?= local
TF_DIR     = terraform/environments/$(ENV)

CYAN      := \033[0;36m
GREEN     := \033[0;32m
YELLOW    := \033[0;33m
RED       := \033[0;31m
RESET     := \033[0m

build:
	go build -o $(BINARY) ./cmd/server

run: build
	./$(BINARY)

test:
	go test ./... -v -race -timeout 60s

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

smoke-test:
	bash scripts/test_all.sh

## visualize: Generate topology from terraform output and open the UI (make visualize ENV=dev)
visualize:
	@echo "$(CYAN)Generating topology from Terraform output...$(RESET)"
	@if [ ! -f "$(TF_DIR)/terraform.tfstate" ] && [ -z "$$(terraform -chdir=$(TF_DIR) output -json 2>/dev/null)" ]; then \
		echo "$(RED)ERROR: No terraform state found for ENV=$(ENV)$(RESET)"; \
		echo "$(YELLOW)Run 'make tf-apply ENV=$(ENV)' first$(RESET)"; \
		exit 1; \
	fi
	@node scripts/generate-topology.js $(ENV)
	@echo "$(CYAN)Starting UI...$(RESET)"
	@cd ui/topology-visualizer && npm install --silent 2>/dev/null && npm run dev &
	@sleep 2
	@echo "$(GREEN)✓ Visualizer running at http://localhost:5173$(RESET)"

## open-ui: Open the visualizer without regenerating topology
open-ui:
	@echo "$(CYAN)Starting UI (using existing topology.js)...$(RESET)"
	@cd ui/topology-visualizer && npm run dev &
	@sleep 2
	@echo "$(GREEN)✓ Visualizer running at http://localhost:5173$(RESET)"

# ── Terraform examples ────────────────────────────────────────────────────────
# Each target inits (if needed) then applies. Edit terraform.tfvars in the
# example directory to change any value before running.

tf-apply:
	@echo "$(CYAN)Applying Terraform for ENV=$(ENV)...$(RESET)"
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=$(TF_DIR) apply $(TF_ARGS)
	@echo "$(CYAN)Regenerating topology...$(RESET)"
	@node scripts/generate-topology.js $(ENV)
	@echo "$(GREEN)✓ topology.js updated — refresh http://localhost:5173 if the UI is open$(RESET)"

tf-destroy:
	@echo "$(CYAN)Destroying Terraform for ENV=$(ENV)...$(RESET)"
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=$(TF_DIR) destroy $(TF_ARGS)
	@echo "$(CYAN)Regenerating topology...$(RESET)"
	@node scripts/generate-topology.js $(ENV)
	@echo "$(GREEN)✓ topology.js updated — refresh http://localhost:5173 if the UI is open$(RESET)"

tf-01:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/01_subscription init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/01_subscription apply $(TF_ARGS)

tf-02:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/02_resource_group init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/02_resource_group apply $(TF_ARGS)

tf-03:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/03_key_vault init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/03_key_vault apply $(TF_ARGS)

tf-04:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/04_logic_app init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/04_logic_app apply $(TF_ARGS)

tf-05:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/05_function_app init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/05_function_app apply $(TF_ARGS)

tf-06:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/06_event_hub init -upgrade -reconfigure
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/06_event_hub apply $(TF_ARGS)

tf-destroy-01:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/01_subscription destroy $(TF_ARGS)

tf-destroy-02:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/02_resource_group destroy $(TF_ARGS)

tf-destroy-03:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/03_key_vault destroy $(TF_ARGS)

tf-destroy-04:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/04_logic_app destroy $(TF_ARGS)

tf-destroy-05:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/05_function_app destroy $(TF_ARGS)

tf-destroy-06:
	ARM_ENDPOINT=$(ARM_EP) terraform -chdir=terraform/examples/06_event_hub destroy $(TF_ARGS)
