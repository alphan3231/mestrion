// Package cli parses command-line flags and hands control to the app layer.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/winstonajr/mestrion/internal/agent"
	"github.com/winstonajr/mestrion/internal/app"
	"github.com/winstonajr/mestrion/internal/i18n"
	"github.com/winstonajr/mestrion/internal/tui"
	"github.com/winstonajr/mestrion/internal/version"
)

// Run executes the mestrion CLI with the given arguments.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var err error
	args, language, err := languageArgs(args)
	if err != nil {
		return err
	}
	if err := i18n.SetOverride(language); err != nil {
		return err
	}
	if len(args) > 0 {
		switch args[0] {
		case "backup":
			return runBackup(args[1:], stdout, stderr)
		case "restore":
			return runRestore(args[1:], stdout, stderr)
		case "help":
			args = []string{"-h"}
		}
	}
	fs := flag.NewFlagSet("mestrion", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		_           = fs.String("lang", string(i18n.Current()), i18n.T("interface language (en or pt-BR)", "idioma da interface (en ou pt-BR)"))
		agentID     = fs.String("agent", agent.Default().ID, i18n.T("ACP agent (most→least used): ", "agente ACP (mais usado→menos usado): ")+agent.Summary())
		bin         = fs.String("bin", "", i18n.T("path to the agent binary (profile default)", "caminho do binário do agente (padrão do perfil)"))
		cont        = fs.Bool("c", false, i18n.T("continue the most recent session in this directory", "continua a sessão mais recente deste diretório"))
		resume      = fs.String("r", "", i18n.T("resume the session by ID", "retoma a sessão pelo ID"))
		pick        = fs.Bool("resume", false, i18n.T("choose a session to resume", "escolhe uma sessão para retomar"))
		model       = fs.String("model", "", i18n.T("model ID (agent-specific)", "ID do modelo (específico do agente)"))
		mode        = fs.String("mode", "", i18n.T("agent mode (agent-specific)", "modo do agente (específico do agente)"))
		preset      = fs.String("preset", "", i18n.T("skill preset to attach to the first message", "preset de skills a anexar na primeira mensagem"))
		listSkills  = fs.Bool("list-skills", false, i18n.T("list discovered skills and exit", "lista as skills encontradas e sai"))
		skipPerms   = fs.Bool("dangerously-skip-permissions", false, i18n.T("auto-approve all permission requests", "aprova todas as permissões automaticamente"))
		showVersion = fs.Bool("version", false, i18n.T("print the version and exit", "mostra a versão e sai"))
	)
	fs.Usage = func() {
		fmt.Fprint(stderr, i18n.T(
			"Usage: mestrion [options]\nCommands: backup, restore, doctor (see mestrion backup -h)\n\nOptions:\n",
			"Uso: mestrion [opções]\nComandos: backup, restore, doctor (veja mestrion backup -h)\n\nOpções:\n",
		))
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *showVersion {
		fmt.Fprintln(stdout, "mestrion "+version.String())
		return nil
	}

	profile, ok := agent.Lookup(*agentID)
	if !ok {
		return fmt.Errorf(i18n.T("unknown agent %q (available: %s)", "agente %q desconhecido (disponíveis: %s)"), *agentID, agent.Summary())
	}
	if *bin == "" && !profile.Installed() {
		return fmt.Errorf(i18n.T("agent %s is not installed: binary %q not found on PATH", "agente %s não está instalado: binário %q não encontrado no PATH"), profile.Name, profile.Bin)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf(i18n.T("current directory: %w", "diretório atual: %w"), err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf(i18n.T("home directory: %w", "diretório home: %w"), err)
	}

	return app.Run(ctx, app.Config{
		Cwd:             cwd,
		Home:            home,
		Profile:         profile,
		Bin:             *bin,
		SkipPermissions: *skipPerms,
		ListSkills:      *listSkills,
		Stdout:          stdout,
		TUI: tui.Options{
			ResumeID: *resume,
			Pick:     *pick,
			Continue: *cont,
			Model:    *model,
			Mode:     *mode,
			Preset:   *preset,
		},
	})
}

func languageArgs(args []string) ([]string, string, error) {
	filtered := make([]string, 0, len(args))
	language := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--lang":
			if i+1 >= len(args) {
				return nil, "", errors.New(i18n.T("--lang requires a value (en or pt-BR)", "--lang exige um valor (en ou pt-BR)"))
			}
			i++
			language = args[i]
		case strings.HasPrefix(arg, "--lang="):
			language = strings.TrimPrefix(arg, "--lang=")
		default:
			filtered = append(filtered, arg)
		}
	}
	return filtered, language, nil
}
