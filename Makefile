.PHONY: demo clean

# Цвета для вывода
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

demo: ## Запустить демонстрацию CDMA системы
	@echo "$(YELLOW)Очистка старых файлов...$(NC)"
	@rm -f cdma-demo transmitter receiver
	@echo "$(YELLOW)Компиляция программ...$(NC)"
	@go build -o cdma-demo ./cmd/coordinator
	@go build -o transmitter ./cmd/transmitter
	@go build -o receiver ./cmd/receiver
	@echo "$(GREEN)Запуск CDMA демонстрации...$(NC)"
	@./cdma-demo

clean: ## Очистить все файлы
	@echo "$(YELLOW)Очистка файлов...$(NC)"
	@rm -f cdma-demo transmitter receiver shared_channel.json coordinator
	@rm -f signal_*.json result_*.json *.log
	@echo "$(GREEN)Очистка завершена!$(NC)"
