# What CI runs, in the same order. `make check` before every pull request.
.PHONY: check web server specs deploy release-prepare openapi image android run storybook proposal-shots ui-check ui-baselines gosec gosec-sarif govulncheck-sarif

check: web server specs deploy

web:
	cd web && npm ci --no-fund --no-audit && npm run check && npm test

server:
	./scripts/check-go.sh

# The API description, recorded from the server's tests (docs/api.md); `make server` checks it is up to date.
openapi:
	UPDATE_OPENAPI=1 go test ./internal/server

specs:
	OPENSPEC_TELEMETRY=0 npx --yes @fission-ai/openspec@1.14.0 validate --all --strict

# The templates in deploy/, for every platform Read installs on (deploy/README.md).
deploy:
	./scripts/check-deploy.sh

# Moves everything that names a version: make release-prepare VERSION=0.2.0
release-prepare:
	./scripts/release/prepare.sh $(VERSION)

image:
	docker build -t opentodoread .
	./scripts/check-image.sh opentodoread

# The Android app (mobile/README.md): needs a JDK 21 and the Android SDK; CI runs it.
android:
	@command -v java >/dev/null 2>&1 || { echo "make android needs a JDK 21 and the Android SDK (see mobile/README.md)"; exit 1; }
	cd mobile/android && ./gradlew --no-daemon :app:testDebugUnitTest :app:lintDebug :app:assembleDebug :app:assembleRelease :app:bundleRelease
	@echo "  mobile/android/app/build/outputs/apk/debug/app-debug.apk"

# The iOS app (mobile/README.md): needs a Mac with Xcode 16 or newer and XcodeGen (`brew install xcodegen`); CI runs
# it. Unit tests on a simulator, then an unsigned device build, then no third-party library in the binary.
IOS_VERSION ?= $(shell node -p "require('./web/package.json').version" 2>/dev/null || echo 0.0.0)
IOS_BUILD ?= $(shell echo '$(IOS_VERSION)' | awk -F. '{printf "%d", $$1*10000+$$2*100+$$3}')
ios:
	@command -v xcodebuild >/dev/null 2>&1 || { echo "make ios needs Xcode (see mobile/README.md)"; exit 1; }
	@command -v xcodegen >/dev/null 2>&1 || { echo "make ios needs XcodeGen: brew install xcodegen"; exit 1; }
	cd mobile/ios && xcodegen generate --quiet
	@sim=$${SIM:-$$(xcrun simctl list devices available 2>/dev/null | sed -n 's/^[[:space:]]*//; s/ (.*//; /^iPhone/p' | head -1)}; \
	  test -n "$$sim" || { echo "make ios needs an iOS simulator runtime"; exit 1; }; \
	  echo "  simulator: $$sim"; \
	  cd mobile/ios && xcodebuild test -quiet -project Read.xcodeproj -scheme Read -configuration Debug -derivedDataPath build \
	    -destination "platform=iOS Simulator,name=$$sim" OTR_VERSION=$(IOS_VERSION) CURRENT_PROJECT_VERSION=$(IOS_BUILD)
	cd mobile/ios && xcodebuild build -quiet -project Read.xcodeproj -scheme Read -configuration Release -derivedDataPath build \
	  -destination 'generic/platform=iOS' CODE_SIGNING_ALLOWED=NO OTR_VERSION=$(IOS_VERSION) CURRENT_PROJECT_VERSION=$(IOS_BUILD)
	@app=mobile/ios/build/Build/Products/Release-iphoneos/Read.app; \
	  test -f "$$app/Read" || { echo "no app binary at $$app"; exit 1; }; \
	  third=$$(otool -L $$app/Read | tail -n +2 | grep -vE '/System/Library/|/usr/lib/|@rpath/libswift' || true); \
	  if [ -n "$$third" ]; then echo "third-party libraries:"; echo "$$third"; exit 1; fi; \
	  echo "  $$app ($$(du -sk $$app | cut -f1) KB), version $(IOS_VERSION) build $(IOS_BUILD), no third-party library"

# The TestFlight job's first half: a Release archive built unsigned, then signed ad hoc with each target's
# entitlements (scripts/release/ios-testflight.sh). APPLE_TEAM_ID names the team; a placeholder otherwise.
ios-archive:
	scripts/release/ios-testflight.sh archive mobile/ios/build/Read.xcarchive $(IOS_VERSION) $(IOS_BUILD) $(APPLE_TEAM_ID)

# The built app on http://localhost:8080, with its data in ./.data.
run:
	cd web && npm run build
	OTR_DATA_DIR=.data OTR_PUBLIC_URL=http://localhost:8080 go run ./cmd/opentodoread

# The design workbench (primitives, foundations, proposals) on http://localhost:6006.
storybook:
	cd web && npm run storybook

# Shots of a design proposal for the maintainer to choose: make proposal-shots NAME=reader-look
proposal-shots:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	node scripts/proposal-shots.mjs $(NAME)

# The UI gates CI runs on every story (axe in light and dark, visual regression), in the pinned Playwright image.
ui-check:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	./scripts/ui-check/run.sh check

# Rewrites web/src/ui/__screenshots__ after a wanted change; commit the new images with it.
ui-baselines:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	./scripts/ui-check/run.sh baselines

# gosec, security analysis of the Go code, pinned like staticcheck. G101 (names like secrets that hold none) and G304
# (files opened from the data directory) are left out as false positives, as in OpenTodo. CI
# (.github/workflows/security.yml) runs gosec-sarif and sends the findings to the Security tab.
GOSEC := GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/securego/gosec/v2/cmd/gosec@v2.30.0 -exclude=G101,G304 -exclude-generated

gosec:
	mkdir -p web/dist && touch web/dist/.keep
	$(GOSEC) -quiet ./...

gosec-sarif:
	mkdir -p web/dist && touch web/dist/.keep
	$(GOSEC) -quiet -no-fail -fmt sarif -out gosec.sarif ./...

# govulncheck for the Security tab; scripts/check-go.sh runs the same version and fails on any finding.
govulncheck-sarif:
	mkdir -p web/dist && touch web/dist/.keep
	GOTOOLCHAIN=$$(go env GOVERSION) go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -format sarif ./... >govulncheck.sarif
