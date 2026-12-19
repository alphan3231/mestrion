package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/winstonajr/mestrion/internal/agent"
	"github.com/winstonajr/mestrion/internal/backup"
)

func runBackup(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mestrion backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		output      = fs.String("o", "", "arquivo de saída .tar.gz (padrão: mestrion-backup-AAAAMMDD-HHMMSS.tar.gz)")
		agentsFlag  = fs.String("agents", strings.Join(agent.Names(), ","), "agentes a incluir, separados por vírgula")
		includeAuth = fs.Bool("include-auth", false, "inclui tokens e credenciais de login (por padrão ficam de fora)")
		force       = fs.Bool("force", false, "sobrescreve o arquivo de saída se já existir")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Uso: mestrion backup [opções]\n\nCria um arquivo com configurações, skills, MCPs e todo o histórico de sessões dos agentes.\n\nOpções:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumento inesperado: %q (use -o para escolher o arquivo de saída)", fs.Arg(0))
	}

	profiles, err := resolveProfiles(*agentsFlag)
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("diretório home: %w", err)
	}
	out := *output
	if out == "" {
		out = "mestrion-backup-" + time.Now().Format("20060102-150405") + ".tar.gz"
	}
	if !*force {
		if _, err := os.Stat(out); err == nil {
			return fmt.Errorf("arquivo %q já existe (use --force para sobrescrever)", out)
		}
	}

	res, err := backup.Create(backup.Options{
		Home:          home,
		Agents:        profiles,
		IncludeShared: true,
		IncludeAuth:   *includeAuth,
		Output:        out,
		Force:         *force,
	})
	const maxWarnings = 10
	for i, w := range res.Warnings {
		if i == maxWarnings {
			fmt.Fprintf(stderr, "aviso: ... e mais %d aviso(s)\n", len(res.Warnings)-maxWarnings)
			break
		}
		fmt.Fprintln(stderr, "aviso:", w)
	}
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Backup criado: %s (%s)\n", res.Path, humanBytes(res.Size))
	for _, a := range res.Manifest.Agents {
		fmt.Fprintf(stdout, "  %-14s %d arquivos, %s\n", a.ID, a.Files, humanBytes(a.Bytes))
	}
	if !*includeAuth {
		fmt.Fprintln(stdout, "Credenciais e tokens não foram incluídos; faça login de novo no destino ou use --include-auth.")
	}
	return nil
}

func runRestore(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mestrion restore", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		dest   = fs.String("dest", "", "diretório de destino (padrão: home do usuário)")
		force  = fs.Bool("force", false, "sobrescreve arquivos que já existem no destino")
		dryRun = fs.Bool("dry-run", false, "só mostra o que seria restaurado, sem gravar nada")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Uso: mestrion restore [opções] <arquivo.tar.gz>\n\nRestaura configurações, skills e históricos de sessão de um backup.\n\nOpções:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return errors.New("informe o arquivo de backup")
	}
	archive := fs.Arg(0)

	home := *dest
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("diretório home: %w", err)
		}
	}

	res, err := backup.Restore(backup.RestoreOptions{
		Archive: archive,
		Home:    home,
		Force:   *force,
		DryRun:  *dryRun,
	})
	if len(res.Conflicts) > 0 {
		for i, c := range res.Conflicts {
			if i == 8 {
				fmt.Fprintf(stderr, "  ... e mais %d conflito(s)\n", len(res.Conflicts)-i)
				break
			}
			fmt.Fprintln(stderr, "  conflito:", c)
		}
	}
	if err != nil {
		return err
	}

	if *dryRun {
		fmt.Fprintf(stdout, "Simulação: %s restauraria %d arquivos e %d symlinks (%s) em %s\n",
			archive, res.Files, res.Symlinks, humanBytes(res.Bytes), home)
	} else {
		fmt.Fprintf(stdout, "Backup restaurado em %s: %d arquivos e %d symlinks (%s)\n",
			home, res.Files, res.Symlinks, humanBytes(res.Bytes))
	}
	for _, a := range res.Manifest.Agents {
		fmt.Fprintf(stdout, "  %-14s %d arquivos, %s\n", a.ID, a.Files, humanBytes(a.Bytes))
	}
	if !res.Manifest.IncludeAuth {
		fmt.Fprintln(stdout, "Este backup não tinha credenciais; se algum agente pedir login, autentique-se novamente.")
	}
	return nil
}

func resolveProfiles(csv string) ([]agent.Profile, error) {
	var out []agent.Profile
	seen := map[string]bool{}
	for _, raw := range strings.Split(csv, ",") {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if strings.EqualFold(id, "all") || strings.EqualFold(id, "todos") {
			for _, p := range agent.All() {
				if !seen[p.ID] {
					seen[p.ID] = true
					out = append(out, p)
				}
			}
			continue
		}
		p, ok := agent.Lookup(id)
		if !ok {
			return nil, fmt.Errorf("agente %q desconhecido (disponíveis: %s)", id, agent.Summary())
		}
		if !seen[p.ID] {
			seen[p.ID] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("nenhum agente selecionado")
	}
	return out, nil
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
