package gorolegen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type parsedArguments struct {
	Positionals []string
	Flags       map[string][]string
}

func Run(argv []string) (int, error) {
	for _, token := range argv {
		if token == "--help" {
			writeOutput(getHelpText())
			return 0, nil
		}
	}

	if len(argv) == 0 {
		writeOutput(getHelpText())
		return 0, nil
	}

	command := argv[0]
	rest := argv[1:]

	switch command {
	case "render":
		return handleRender(rest)
	case "migrate":
		return handleMigrate(rest)
	default:
		return 0, newError(fmt.Sprintf(`unknown command "%s"`, command), ErrorDetails{})
	}
}

func handleRender(argv []string) (int, error) {
	if len(argv) == 0 {
		return 0, newError(`expected "role" or "terraform" after "render"`, ErrorDetails{})
	}

	subcommand := argv[0]
	parsed, err := parseArguments(argv[1:])
	if err != nil {
		return 0, err
	}

	specPath, err := requireSingleFlag(parsed, "--spec")
	if err != nil {
		return 0, err
	}

	specPath, err = filepath.Abs(specPath)
	if err != nil {
		return 0, err
	}

	bundlePaths := requireRepeatedFlag(parsed, "--bundle")
	resolvedBundles := make([]string, 0, len(bundlePaths))

	for _, bundlePath := range bundlePaths {
		resolvedPath, err := filepath.Abs(bundlePath)
		if err != nil {
			return 0, err
		}

		resolvedBundles = append(resolvedBundles, resolvedPath)
	}

	outputPath, err := optionalSingleFlag(parsed, "--out")
	if err != nil {
		return 0, err
	}

	roleSpec, err := LoadRoleSpec(specPath)
	if err != nil {
		return 0, err
	}

	bundles := make([]AwsPermissionBundle, 0, len(resolvedBundles))

	for _, bundlePath := range resolvedBundles {
		bundle, err := LoadPermissionBundle(bundlePath)
		if err != nil {
			return 0, err
		}

		bundles = append(bundles, bundle)
	}

	plan, err := PlanAWSRole(roleSpec, bundles)
	if err != nil {
		return 0, err
	}

	var output string

	switch subcommand {
	case "role":
		output = RenderRoleYAML(plan)
	case "terraform":
		output = RenderTerraform(plan)
	default:
		return 0, newError(`expected "role" or "terraform" after "render"`, ErrorDetails{})
	}

	if err := emitOutput(output, outputPath); err != nil {
		return 0, err
	}

	return 0, nil
}

func handleMigrate(argv []string) (int, error) {
	if len(argv) == 0 || argv[0] != "aws-legacy" {
		return 0, newError(`expected "aws-legacy" after "migrate"`, ErrorDetails{})
	}

	parsed, err := parseArguments(argv[1:])
	if err != nil {
		return 0, err
	}

	inputPath, err := requireSingleFlag(parsed, "--input")
	if err != nil {
		return 0, err
	}

	inputPath, err = filepath.Abs(inputPath)
	if err != nil {
		return 0, err
	}

	outputPath, err := optionalSingleFlag(parsed, "--out")
	if err != nil {
		return 0, err
	}

	legacyManifest, err := LoadLegacyAwsManifest(inputPath)
	if err != nil {
		return 0, err
	}

	roleSpec := MigrateLegacyAWSManifest(legacyManifest)
	output := RenderRoleSpecYAML(roleSpec)

	if err := emitOutput(output, outputPath); err != nil {
		return 0, err
	}

	return 0, nil
}

func parseArguments(argv []string) (parsedArguments, error) {
	positionals := []string{}
	flags := map[string][]string{}

	for index := 0; index < len(argv); index++ {
		token := argv[index]

		if !strings.HasPrefix(token, "--") {
			positionals = append(positionals, token)
			continue
		}

		if index+1 >= len(argv) || strings.HasPrefix(argv[index+1], "--") {
			return parsedArguments{}, newError("missing value for "+token, ErrorDetails{})
		}

		flags[token] = append(flags[token], argv[index+1])
		index++
	}

	if len(positionals) > 0 {
		return parsedArguments{}, newError("unexpected positional arguments: "+stringsJoin(positionals, ", "), ErrorDetails{})
	}

	return parsedArguments{
		Positionals: positionals,
		Flags:       flags,
	}, nil
}

func requireSingleFlag(parsed parsedArguments, flagName string) (string, error) {
	values := parsed.Flags[flagName]
	if len(values) != 1 {
		return "", newError("expected exactly one "+flagName, ErrorDetails{})
	}

	return values[0], nil
}

func requireRepeatedFlag(parsed parsedArguments, flagName string) []string {
	return append([]string{}, parsed.Flags[flagName]...)
}

func optionalSingleFlag(parsed parsedArguments, flagName string) (string, error) {
	values := parsed.Flags[flagName]
	if len(values) > 1 {
		return "", newError("expected at most one "+flagName, ErrorDetails{})
	}

	if len(values) == 0 {
		return "", nil
	}

	return values[0], nil
}

func emitOutput(output string, outputPath string) error {
	if outputPath == "" {
		writeOutput(output)
		return nil
	}

	absoluteOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}

	return writeTextFile(absoluteOutputPath, output)
}

func writeOutput(output string) {
	_, _ = os.Stdout.WriteString(output)
}

func getHelpText() string {
	return strings.Join([]string{
		"rolegen",
		"",
		"Commands:",
		"  render role --spec <file> [--bundle <file> ...] [--out <file>]",
		"  render terraform --spec <file> [--bundle <file> ...] [--out <file>]",
		"  migrate aws-legacy --input <file> [--out <file>]",
		"",
	}, "\n")
}
