// The overlay holds lesson code that builds only as module "lesson" in a
// learner's workspace. This file keeps it out of the go-course module, so
// "go build ./..." and the linters at the repository root skip it.
module lesson

go 1.25
