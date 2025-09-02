package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/RaphaelPour/matrix/internal"
)

func Default[T any](defaultValue T, value T, ok bool) T {
	if ok {
		return value
	}
	return defaultValue
}

func main() {
	buildInfo, _ := debug.ReadBuildInfo()

	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout,
			&slog.HandlerOptions{
				AddSource: true,
				Level:     slog.LevelDebug,
			},
		),
	)
	logger.Info(
		"matrix",
		slog.Any("args", os.Args),
		slog.String("go.version", runtime.Version()),
		slog.String("module", buildInfo.Main.Version),
	)
	ctx := internal.ContextWithLogger(context.Background(), logger)

	if len(os.Args) > 1 {
		img, err := os.ReadFile(os.Args[1])
		if err != nil {
			fmt.Println(err)
			return
		}

		kvm, err := NewKVM(img)
		if err != nil {
			fmt.Println(err)
			return
		}
		if err := kvm.Run(ctx); err != nil {
			fmt.Println(err)
		}
		return
	}

	dbg, err := NewDebugger(boot_out, "boot_out.bin")
	if err != nil {
		fmt.Println(err)
		return
	}
	dbg.REPL(ctx)
}
