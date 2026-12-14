define log

	printf "\033[34m*** %s\033[0m\n" $(1)
endef

define warn
	printf "\033[33mWarning: %s\033[0m\n" $(1)
endef

define err
	printf "\033[31mError: %s\033[0m\n" $(1)
endef

help: ## Show this help message
	@echo "Valid script operations:"
	@fgrep -h "##" $(MAKEFILE_LIST) | fgrep -v fgrep | awk '{split($$0, a, ":.*##*"); printf "\033[0;32m%-18s\033[m #%s\n", a[1], a[2]}'

#-----------------#
#  Local dev      #
#-----------------#

up-dev: # Mount the container for dev purpose
	docker compose --profile dev up -d

down-dev: # Stop and remove all mounted services (for dev)
	docker compose --profile dev down --remove-orphans

zsh-mode: up-dev # hands on container terminal
	docker compose exec dev /bin/zsh
