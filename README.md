# orbita

Interface de terminal para o Antigravity. Usa o `agy acp` (Agent Client Protocol) por baixo: mesma conta, cota, skills, MCPs, plugins e permissões do `agy`.

## Uso

```sh
go build -o orbita ./cmd/orbita && install orbita ~/.local/bin/
orbita                 # nova sessão no diretório atual
orbita -c              # continua a sessão mais recente deste diretório
orbita --resume        # escolhe uma sessão
orbita -r <id>         # retoma pelo ID
orbita --preset backend --model gemini-4-neon-high --mode plan
orbita --list-skills
```

## Skills

- `ctrl+s` abre o seletor: busca aproximada, `espaço` marca várias, `enter` confirma.
- `ctrl+a` (no seletor) salva a seleção como preset; aba `presets` aplica ou apaga (`ctrl+x`).
- Digitar `/nome-da-skill` na mensagem também anexa a skill; `tab` completa.
- Cada skill vai embutida como recurso com o `SKILL.md` completo, uma vez por sessão.
- Presets ficam em `~/.config/orbita/presets.json`.

## Teclas

| Tecla | Ação |
|---|---|
| `enter` / `alt+enter` | envia / nova linha |
| `esc` | cancela o turno |
| `ctrl+r` / `ctrl+n` | sessões / nova sessão |
| `shift+tab` | alterna o modo (default, accept-edits, auto, plan) |
| `ctrl+t` / `ctrl+o` | mostra pensamentos / saídas de ferramentas |
| `pgup` `pgdn`, mouse | rolagem |
| `ctrl+c` | limpa, cancela ou sai (duas vezes) |

Skills são buscadas em `.agents/skills` (do diretório até a raiz do repo), `~/.gemini/config/skills`, `~/.gemini/antigravity-cli/skills` e nas builtin.
