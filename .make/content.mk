.PHONY: lessons import lessonfix go-update go-version-files

# Every example runs, every exercise fails with its starting code and passes
# with its solution.
lessons: up ## Check every lesson as a learner meets it
	$(GO) test -count=1 -run '^TestLessons' -lessons .

# Hand-written lessons are not touched.
import: up ## Rebuild the imported lessons from the upstream commits in tools/importcourse/sources.json
	$(GO) run ./tools/importcourse -fetch

# Lessons in tools/lessonfix/fix/keep.json keep their older form on purpose.
lessonfix: up ## Rewrite lesson code to the forms of the Go release in .go-version
	$(GO) run ./tools/lessonfix -content _content -overlay tools/importcourse/overlay

# Afterwards read the release notes for lessons worth adding.
go-update: ## Move the course to another Go release: make go-update VERSION=1.28.0
	printf '%s\n' "$(VERSION)" | grep -Eqx '1\.[0-9]+\.[0-9]+' || { echo "usage: make go-update VERSION=1.28.0"; exit 2; }
	printf '%s\n' "$(VERSION)" > .go-version
	$(MAKE) down image-build up
	$(MAKE) go-version-files lessonfix check

# TestGoVersionIsWrittenOnce checks these files.
go-version-files: up ## Write the Go version into the files that repeat it
	$(GO) mod edit -go=$(basename $(GO_VERSION)).0
	$(GO) mod edit -modfile=tools.mod -go=$(GO_VERSION)
	sed -i -E 's/needs Go [0-9]+\.[0-9]+ or newer/needs Go $(basename $(GO_VERSION)) or newer/' README.md
	sed -i -E '/^module lesson$$/,/^```$$/ s/^go [0-9]+\.[0-9]+$$/go $(basename $(GO_VERSION))/' _content/packages/modules/lesson.md
	sed -i -E 's/^go [0-9]+\.[0-9]+$$/go $(basename $(GO_VERSION))/' tools/importcourse/overlay/go.mod
