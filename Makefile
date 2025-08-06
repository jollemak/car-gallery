.PHONY: all run go-server js-server kill

PID_FILE := server.pid

all: run

run:
	@echo "Starting both servers..."
	@$(MAKE) -C $(CURDIR)/api run & echo $$! >> $(PID_FILE)
	@$(MAKE) -C $(CURDIR)/server run & echo $$! >> $(PID_FILE)
	@wait

js-server:
	@echo "Starting JS server..."
	@cd $(CURDIR)/api && make run & echo $$! >> $(PID_FILE)

go-server:
	@echo "Starting Go server..."
	@cd $(CURDIR)/cars-server && go run . & echo $$! >> $(PID_FILE)

kill:
	@echo "Shutting down servers..."
	@if lsof -ti :8080 > /dev/null; then lsof -ti :8080 | xargs kill -9; fi
	@if lsof -ti :3000 > /dev/null; then lsof -ti :3000 | xargs kill -9; fi
	@echo "Servers stopped."


    

