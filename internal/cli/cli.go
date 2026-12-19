// Package cli parses command-line flags and hands control to the app layer.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/winstonajr/mestrion/internal/agent"
	"github.com/winstonajr/mestrion/internal/app"
	"github.com/winstonajr/mestrion/internal/tui"
	"github.com/winstonajr/mestrion/internal/version"
)

// Run executes the mestrion CLI with the given arguments.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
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
		agentID     = fs.String("agent", agent.Default().ID, "agente ACP (mais usado→menos usado): "+agent.Summary())
		bin         = fs.String("bin", "", "caminho do binário do agente (padrão do perfil)")
		cont        = fs.Bool("c", false, "continua a sessão mais recente deste diretório")
		resume      = fs.String("r", "", "retoma a sessão pelo ID")
		pick        = fs.Bool("resume", false, "escolhe uma sessão para retomar")
		model       = fs.String("model", "", "ID do modelo (específico do agente)")
		mode        = fs.String("mode", "", "modo do agente (específico do agente)")
		preset      = fs.String("preset", "", "preset de skills a anexar na primeira mensagem")
		listSkills  = fs.Bool("list-skills", false, "lista as skills encontradas e sai")
		skipPerms   = fs.Bool("dangerously-skip-permissions", false, "aprova todas as permissões automaticamente")
		showVersion = fs.Bool("version", false, "mostra a versão e sai")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Uso: mestrion [opções]\nComandos: backup, restore (veja mestrion backup -h)\n\nOpções:\n")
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
		return fmt.Errorf("agente %q desconhecido (disponíveis: %s)", *agentID, agent.Summary())
	}
	if *bin == "" && !profile.Installed() {
		return fmt.Errorf("agente %s não está instalado: binário %q não encontrado no PATH", profile.Name, profile.Bin)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("diretório atual: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("diretório home: %w", err)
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
