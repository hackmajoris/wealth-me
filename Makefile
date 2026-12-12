APP := server
BIN := .bin/$(APP)
DB_PATH ?= data/wealth.db

.PHONY: build serve dev clean generate \
        test lint fmt \
        web-dev web-build web-fmt web-fmt-check \
        up down logs \
        demo demo-dev site site-build \
        desktop desktop-run desktop-app desktop-install desktop-icon

# ── Build ──────────────────────────────────────────────────────────────────────

build: web-build
	CGO_ENABLED=1 go build -ldflags="-s -w" -o $(BIN) ./cmd/$(APP)

serve: build
	$(BIN)

dev: build
	npx --prefix web concurrently \
		--names "server,web" \
		--prefix-colors "cyan.bold,green.bold" \
		--kill-others-on-fail \
		"DB_PATH=\"$(DB_PATH)\" DB_KEY=$$DB_KEY $(BIN)" \
		"cd web && npm run dev"

clean:
	rm -rf .bin/ web/dist/ web/dist-demo/ pkg/web/dist/ dist-site/

generate:
	go generate ./...

# ── Quality ────────────────────────────────────────────────────────────────────

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

fmt:
	find . -name "*.go" -not -path "*/vendor/*" | xargs gofmt -w
	find . -name "*.go" -not -path "*/vendor/*" | xargs goimports -w
	cd web && npm run format

# ── Web ────────────────────────────────────────────────────────────────────────

web-dev:
	cd web && npm run dev

web-fmt:
	cd web && npm run format

web-fmt-check:
	cd web && npm run format:check

# ── Desktop ───────────────────────────────────────────────────────────────────

DESKTOP_BIN := .bin/wealth-me-desktop
ifeq ($(shell uname -s),Darwin)
DESKTOP_CGO_LDFLAGS := -framework UniformTypeIdentifiers
endif

# Native window via Wails, same handler as the server, no port opened.
# Linux needs libgtk-3-dev and libwebkit2gtk-4.0-dev.
desktop: web-build
	CGO_ENABLED=1 CGO_LDFLAGS="$(DESKTOP_CGO_LDFLAGS)" \
		go build -tags desktop,production -ldflags="-s -w" -o $(DESKTOP_BIN) ./cmd/desktop

# Loads .env like docker compose does, so DB_KEY and DATA_DIR apply here too.
desktop-run: desktop
	set -a; [ -f .env ] && . ./.env; set +a; \
		DB_PATH="$${DB_PATH:-$${DATA_DIR:+$$DATA_DIR/wealth.db}}" $(DESKTOP_BIN)

# macOS app bundle. Unsigned: other Macs need right-click > Open the first time.
DESKTOP_APP := .bin/Wealth Me.app
DESKTOP_RES := cmd/desktop/darwin
VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//')

desktop-app: desktop
	rm -rf "$(DESKTOP_APP)"
	mkdir -p "$(DESKTOP_APP)/Contents/MacOS" "$(DESKTOP_APP)/Contents/Resources"
	cp $(DESKTOP_BIN) "$(DESKTOP_APP)/Contents/MacOS/wealth-me"
	cp $(DESKTOP_RES)/AppIcon.icns "$(DESKTOP_APP)/Contents/Resources/"
	sed 's/{{VERSION}}/$(or $(VERSION),0.0.0)/g' $(DESKTOP_RES)/Info.plist > "$(DESKTOP_APP)/Contents/Info.plist"
	codesign --force --deep --sign - "$(DESKTOP_APP)"
	@echo "built $(DESKTOP_APP)"

desktop-install: desktop-app
	rm -rf "/Applications/Wealth Me.app"
	cp -R "$(DESKTOP_APP)" /Applications/
	@echo "installed /Applications/Wealth Me.app"

# Regenerate AppIcon.icns from icon.svg (only needed when the logo changes).
desktop-icon:
	rm -rf .bin/AppIcon.iconset && mkdir -p .bin/AppIcon.iconset
	for s in 16 32 128 256 512; do \
		swift $(DESKTOP_RES)/render-icon.swift $(DESKTOP_RES)/icon.svg .bin/AppIcon.iconset/icon_$${s}x$${s}.png $$s; \
		swift $(DESKTOP_RES)/render-icon.swift $(DESKTOP_RES)/icon.svg .bin/AppIcon.iconset/icon_$${s}x$${s}@2x.png $$((s*2)); \
	done
	iconutil -c icns .bin/AppIcon.iconset -o $(DESKTOP_RES)/AppIcon.icns

# ── Demo ──────────────────────────────────────────────────────────────────────

# Build the in-browser demo (mock API, sample data, no backend) and serve it.
demo:
	cd web && npm ci && npm run build:demo
	@echo "demo: http://localhost:8199/"
	cd web && npx vite preview --outDir dist-demo --port 8199 --strictPort

# Run the frontend against the mock API with hot reload.
demo-dev:
	cd web && npm run dev:demo

# ── GitHub Pages site ─────────────────────────────────────────────────────────

# Assemble the Pages site into dist-site/: landing page (site/) at the root,
# demo at /demo/. Same artifact that .github/workflows/pages.yml publishes.
site-build:
	cd web && npm ci && npm run build:demo
	rm -rf dist-site
	cp -R site dist-site
	cp -R web/dist-demo dist-site/demo

# Build the Pages site and serve it locally.
site: site-build
	@echo "site: http://localhost:8199/  demo: http://localhost:8199/demo/"
	cd web && npx vite preview --outDir ../dist-site --port 8199 --strictPort

web-build:
	cd web && npm ci && npm run build
	@mkdir -p pkg/web/dist
	cp -r web/dist/. pkg/web/dist/

# ── Docker ────────────────────────────────────────────────────────────────────

up: web-build
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f
