.PHONY: new run check-day

DIR = day$(shell printf %02d $(DAY))

check-day:
	@test -n "$(DAY)" || { echo "usage: make <target> DAY=n"; exit 1; }

new: check-day
	@test ! -e $(DIR) || { echo "$(DIR) already exists"; exit 1; }
	@mkdir $(DIR)
	@cp template/main.go $(DIR)/main.go
	@touch $(DIR)/input.txt
	@echo "created $(DIR) — paste your input into $(DIR)/input.txt"

run: check-day
	@cd $(DIR) && go run .
