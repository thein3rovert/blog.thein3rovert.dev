TEMPL ?= templ
AIR   ?= air
TW    ?= tailwindcss
BIN   ?= ./bin/site
ADDR  ?= :5173

.PHONY: generate css build static dev dev-css dev-air serve test clean

generate: ## generate templ Go code
	$(TEMPL) generate

css: ## one-shot Tailwind v4 build
	mkdir -p assets/static/css
	$(TW) -i styles/tailwind.css -o assets/static/css/site.css --minify

build: generate css ## build the self-contained production binary
	go build -o $(BIN) ./cmd/site

static: build ## render static site to dist/
	$(BIN) -mode build -out dist

dev: ## Tailwind watch + air (templ generate, rebuild, run -mode dev)
	$(MAKE) -j2 dev-css dev-air

dev-css:
	mkdir -p assets/static/css
	$(TW) -i styles/tailwind.css -o assets/static/css/site.css --watch

dev-air:
	SITE_ADDR=$(ADDR) $(AIR)

serve: build ## run the production server
	SITE_ADDR=$(ADDR) $(BIN) -mode serve

test: generate css ## run all Go tests
	go test -v ./...

clean:
	rm -rf bin tmp dist assets/static/css/site.css
