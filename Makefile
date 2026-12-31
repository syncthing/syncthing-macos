all: debug
debug:
	xcodebuild -workspace "syncthing.xcworkspace" -derivedDataPath $(PWD) -configuration Debug -scheme syncthing
debug-dist:
	mkdir -p Build/Products/Debug/dist
	cp -r Build/Products/Debug/Syncthing.app Build/Products/Debug/dist
debug-dmg:
	xcodebuild -workspace "syncthing.xcworkspace" -derivedDataPath $(PWD) -configuration Debug -scheme syncthing-dmg
release:
	xcodebuild -workspace "syncthing.xcworkspace" -derivedDataPath $(PWD) -configuration Release -scheme syncthing
release-dmg:
	xcodebuild -workspace "syncthing.xcworkspace" -derivedDataPath $(PWD) -configuration Release -scheme syncthing-dmg
update-release:
	$(MAKE) -C cmd/update-release run
clean:
	rm -Rf Build Index Logs ModuleCache.noindex info.plist

.PHONY: test
test:
	@set -e; dir=$$(mktemp -d); trap 'rm -f "$$dir/test"; rmdir "$$dir"' EXIT; \
	swiftc syncthing/DaemonProcess.swift tests/DaemonProcessTests.swift -o "$$dir/test"; \
	"$$dir/test"
