package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

func main() {
	file := flag.String("file", "workloads.json", "path to the JSON workload file")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [--file path] [model ...]\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	models, err := loadWorkloads(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "LabLens:", err)
		os.Exit(1)
	}
	printReport(os.Stdout, models, flag.Args())
}

func printReport(out io.Writer, models map[string]Workload, names []string) {
	if len(names) == 0 {
		names = slices.Sorted(maps.Keys(models))
	}

	fmt.Fprintln(out, "LabLens - AI Resource Monitor")
	fmt.Fprintln(out)
	const row = "%-12s %-10v %-8v %-12s %s\n"
	fmt.Fprintf(out, row, "MODEL", "REPLICAS", "CPU", "MEMORY", "RESULT")

	for _, name := range names {
		workload, exists := models[name]
		result := evaluate(workload, exists)
		if !exists {
			fmt.Fprintf(out, row, name, "-", "-", "-", result)
			continue
		}

		memory := "unknown"
		if workload.Memory != nil {
			memory = fmt.Sprintf("%d MiB", *workload.Memory)
		}
		fmt.Fprintf(out, row, name, workload.Replicas, workload.CPU, memory, result)
	}
}
