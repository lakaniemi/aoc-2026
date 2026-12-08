package main

import (
	"os"

	"github.com/GiGurra/boa/pkg/boa"
	"github.com/spf13/cobra"

	"github.com/lakaniemi/aoc-2026/internal/tasks"
)

type Params struct {
	Task      int    `descr:"the task number"`
	InputFile string `descr:"input file location"`
}

func main() {
	boa.CmdT[Params]{
		Use:   "aoc-2026",
		Short: "Runner for AOC-2026 solutions.",
		RunFunc: func(params *Params, cmd *cobra.Command, args []string) {
			fileContents, err := os.ReadFile(params.InputFile)
			if err != nil {
				panic(err)
			}

			switch params.Task {
			case 1:
				tasks.Task1(fileContents)
			case 2:
				tasks.Task2(fileContents)
			case 3:
				tasks.Task3(fileContents)
			case 4:
				tasks.Task4(fileContents)
			default:
				panic("Invalid task")
			}
		},
	}.Run()
}
