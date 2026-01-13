package main

import (
	"go/build"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/jmatth/loz"
	"go.uber.org/zap"
)

func main() {
	logger := zap.NewExample()
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		panic("https://www.youtube.com/watch?v=tx7YgiIcDaQ")
	}
	for _, dep := range buildInfo.Deps {
		if dep.Path == "go.uber.org/zap" {
			logger.Sugar().Infow("I was built with this version of zap", "path", dep.Path, "version", dep.Version, "sum", dep.Sum)
			break
		}
	}

	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		gopath = build.Default.GOPATH
	}

	zapcache := filepath.Join(gopath, "pkg", "mod", "cache", "download", "go.uber.org", "zap", "@v")
	zapdir, err := os.ReadDir(zapcache)
	if err != nil {
		panic(err)
	}
	zipRegex := regexp.MustCompile(`v\d+\.\d+\.\d+\.zip$`)

	zapVersions := loz.Map1[os.DirEntry, string](loz.IterSlice(zapdir)).
		Filter(func(de os.DirEntry) bool {
			return zipRegex.Match([]byte(de.Name()))
		}).
		Map(func(de os.DirEntry) string {
			segments := strings.Split(de.Name(), ".")
			return strings.Join(segments[0:len(segments)-1], ".")
		}).
		CollectSlice()
	logger.Sugar().Infow("Found zap versions in your GOPATH cache", "versions", zapVersions)
}
