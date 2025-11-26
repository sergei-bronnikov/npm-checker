package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/urfave/cli/v2"
)

const appVersion = "0.1.0"

type NpmPackage struct {
	Name    string
	Version string
}

var targetPackages = []NpmPackage{
	{Name: "backslash", Version: "0.2.1"},
	{Name: "chalk-template", Version: "1.1.1"},
	{Name: "supports-hyperlinks", Version: "4.1.1"},
	{Name: "has-ansi", Version: "6.0.1"},
	{Name: "simple-swizzle", Version: "0.2.3"},
	{Name: "color-string", Version: "2.1.1"},
	{Name: "error-ex", Version: "1.3.3"},
	{Name: "color-name", Version: "2.0.1"},
	{Name: "is-arrayish", Version: "0.3.3"},
	{Name: "slice-ansi", Version: "7.1.1"},
	{Name: "color-convert", Version: "3.1.1"},
	{Name: "wrap-ansi", Version: "9.0.1"},
	{Name: "ansi-regex", Version: "6.2.1"},
	{Name: "supports-color", Version: "10.2.1"},
	{Name: "strip-ansi", Version: "7.1.1"},
	{Name: "chalk", Version: "5.6.1"},
	{Name: "debug", Version: "4.4.2"},
	{Name: "ansi-styles", Version: "6.2.2"},
}

func main() {
	appName := os.Args[0]
	app := &cli.App{
		Name:        appName,
		Usage:       "Check for specific NPM packages in a given directory",
		Description: "NPM Package Checker scans the specified directory for certain NPM packages and their versions.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "file",
				Aliases: []string{"f"},
				Usage:   "Path to the file containing the list of packages to check",
			},
		},
		Action: func(c *cli.Context) error {
			// args
			args := c.Args().Slice()
			if len(args) != 1 {
				return errors.New("please provide exactly one argument: the path to check")
			}
			path := args[0]
			return checkNpmPackages(c, path)
		},
		EnableBashCompletion: true,
		Version:              appVersion,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Println("Error:", err.Error())
		os.Exit(1)
	}
}

func checkNpmPackages(ctx *cli.Context, path string) error {
	fmt.Println("Checking npm packages in path:", path)
	var foundPackages []string
	cmd := exec.Command("npm", "list", "--all")
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error:", err.Error())
	}
	allPackages := strings.Split(string(output), "\n")

	pathToCheck := ctx.String("file")
	if pathToCheck != "" {
		packages, e := getNpmPackagesFromFile(pathToCheck)
		if e != nil {
			return e
		}
		targetPackages = packages
	}

	for _, pkg := range allPackages {
		for _, target := range targetPackages {
			if strings.Contains(pkg, target.Name) && strings.Contains(pkg, target.Version) {
				foundPackages = append(foundPackages, pkg)
			}
		}
	}

	if len(foundPackages) > 0 {
		for _, pkg := range foundPackages {
			fmt.Println("Found target package:", pkg)
		}
	} else {
		fmt.Println("No target packages found.")
	}
	return nil
}

func getNpmPackagesFromFile(path string) ([]NpmPackage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("could not read file: " + err.Error())
	}
	lines := strings.Split(string(data), "\n")
	var packages []NpmPackage
	for _, line := range lines {
		parts := strings.Split(line, ",")
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			name = strings.Trim(name, "@")
			version := strings.TrimSpace(parts[1])
			packages = append(packages, NpmPackage{Name: name, Version: version})
		}
	}
	return packages, nil
}
