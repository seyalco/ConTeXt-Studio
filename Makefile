.PHONY: build test run setup doctor site clean install-desktop uninstall-desktop
build:
	npm --prefix web ci
	npm --prefix web run build
	mkdir -p bin
	go build -trimpath -o bin/context-studio ./cmd/context-studio
run: build
	./bin/context-studio
setup: build
	./bin/context-studio setup
doctor: build
	./bin/context-studio doctor
# Register the app in the desktop application list (icons + entry).
install-desktop: build
	./scripts/install-desktop-entry.sh
uninstall-desktop:
	./scripts/install-desktop-entry.sh --uninstall
site:
	npm --prefix site ci
	npm --prefix site run build
test:
	npm --prefix web run build
	go test -race ./...
	go vet ./...
	npm --prefix web run test:e2e
clean:
	rm -rf bin web/dist site/dist
	mkdir -p web/dist
	touch web/dist/.gitkeep
