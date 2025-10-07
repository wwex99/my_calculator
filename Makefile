
APP_NAME = my_calculator_core


SRC_DIR = abccore


MAIN_FILE = $(SRC_DIR)/my_calculator_core.go


format:
	go fmt ./$(SRC_DIR)/...


lint:
	go vet ./$(SRC_DIR)/...


test:
	go test ./$(SRC_DIR)/...


build:
	go build -o $(APP_NAME) $(MAIN_FILE)



all: format lint test build
	@echo " успешно., $(APP_NAME)"


clean:
	rm -f $(APP_NAME)

