package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/chzyer/readline"
)

const(
	bootloaderDirectory = "bin"
)

func listFiles(path string) func(string) []string {
	return func(_ string) []string {
		files, err := os.ReadDir(path)
		if err != nil {
			return nil
		}

		result := make([]string, 0)
		for _, file := range files {
			if filepath.Ext(file.Name()) != ".bin" {
				continue
			}
			result = append(result, file.Name())
		}

		return result
	}
}

var completer = readline.NewPrefixCompleter(
	readline.PcItem("l", readline.PcItemDynamic(listFiles("./"))),
	readline.PcItem("load", readline.PcItemDynamic(listFiles("./"))),
)

type Debugger struct {
	imageIdentifier string
	kvm             *KVM
}

func NewDebugger(initialImage []byte, imageIdentifier string) (*Debugger, error) {
	kvm, err := NewKVM(initialImage)
	if err != nil {
		return nil, fmt.Errorf("error setting up kvm with initial image: %w", err)
	}

	return &Debugger{kvm: kvm, imageIdentifier: imageIdentifier}, nil
}

func queryStruct(query string, s any) any {
	current := reflect.ValueOf(s)
	for field := range strings.FieldsFuncSeq(query, func(r rune) bool { return r == '.' }) {
		current = current.FieldByName(field)
	}
	return current
}

func (d *Debugger) REPL(ctx context.Context) {
	shell, err := readline.NewEx(&readline.Config{
		Prompt:          fmt.Sprintf("\033[31m%s>\033[0m ", d.imageIdentifier),
		HistoryFile:     "/tmp/ex5.tmp",
		InterruptPrompt: "^C",
		EOFPrompt:       "quit",
		AutoComplete:    completer,

		HistorySearchFold: true,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	for {
		line, err := shell.Readline()
		if err != nil {
			fmt.Println(err)
			continue
		}

		in := strings.Fields(strings.TrimSpace(line))
		if len(in) < 1 {
			fmt.Println("invalid command")
		} else if len(in) == 1 {
			switch in[0] {
			case "?", "help":
				fmt.Println("__ help __")
				fmt.Println("regs .[field][.field...] .... query registers")
				fmt.Println("sregs .[field][.field...] ... query segment registers")
				fmt.Println("[r]un  ...................... run forever")
				fmt.Println("[s]tep ...................... run until next kvm exit")
				fmt.Println("[k]vm  ...................... dump kvm struct")
				fmt.Println("[d]ump ...................... dump dissassembled bootloader")
				fmt.Println("[l]oad <path> ............... load image")
				fmt.Println("?,help ...................... show help")
				fmt.Println("[q]uit ...................... quit")
				continue
			case "q", "quit":
				return
			case "r", "run":
				if err := d.kvm.Run(ctx); err != nil {
					fmt.Println(err)
				}
			case "s", "step":
				if err, _ := d.kvm.RunStep(ctx); err != nil {
					fmt.Println(err)
				}
			case "k", "kvm":
				fmt.Println(d.kvm)
			case "d", "dump":
				path := filepath.Join(
					bootloaderDirectory, 
					strings.TrimSuffix(d.imageIdentifier, filepath.Ext(d.imageIdentifier)) + ".asm",
				)
				asm, err := os.ReadFile(path)
				if err != nil {
					fmt.Printf("couldn't find asm file %s\n", path)
					continue
				}
				for i, line := range strings.Split(string(asm), "\n") {
					fmt.Printf("%02d %s\n", i+1, line)
				}
			case "ls", "list":
				dir, err := os.ReadDir(bootloaderDirectory)
				if err != nil {
					fmt.Println(err)
				} else {
					images := make([]string, 0)
					for _, entry := range dir {
						if !strings.HasSuffix(entry.Name(), ".bin") {
							continue
						}
						images = append(images, entry.Name())
					}
					fmt.Println(strings.Join(images, " "))
				}
			}
		} else if len(in) == 2 {
			switch in[0] {
			case "sregs":
				sregs, err := d.kvm.SRegs()
				if err != nil {
					fmt.Println(err)
				}
				fmt.Printf("%#v\n", queryStruct(in[1], *sregs))
			case "regs":
				regs, err := d.kvm.Regs()
				if err != nil {
					fmt.Println(err)
					continue
				} else {
					fmt.Printf("%#v\n", queryStruct(in[1], *regs))
				}
			case "l", "load":
				image, err := os.ReadFile(in[1])
				if err != nil {
					fmt.Println(err)
				} else {
					if err := d.kvm.Close(); err != nil {
						fmt.Printf("error closing old kvm instance: %s\n", err)
					}
					if d.kvm, err = NewKVM(image); err != nil {
						fmt.Println(err)
					} else {
						d.imageIdentifier = in[1]
						shell.SetPrompt(fmt.Sprintf("\033[31m%s>\033[0m ", d.imageIdentifier))
					}
				}
			}
		} else {
			fmt.Println("invalid command")
		}
	}
}
