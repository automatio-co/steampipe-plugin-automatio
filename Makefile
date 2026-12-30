STEAMPIPE_INSTALL_DIR ?= ~/.steampipe

install:
	go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/hub.steampipe.io/plugins/automatio-co/automatio@latest/steampipe-plugin-automatio.plugin *.go
