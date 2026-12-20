# Solução de problemas

`mestrion doctor` é somente leitura. Ele verifica binários, versões, presença de arquivos de credenciais, tamanhos estimados de backup, disponibilidade do `sqlite3` e configurações de servidores MCP.

## Problemas na configuração de MCP

`mestrion doctor` lê a configuração MCP de cada agente e informa JSON/TOML inválido, comandos ausentes, nomes de servidores duplicados e referências a variáveis de ambiente não definidas. Cada problema inclui o caminho do arquivo e uma dica de correção. Os mesmos dados aparecem em `mestrion doctor --json` em `agents[].mcp_configs`.

| Agente | Arquivos verificados |
| --- | --- |
| Claude Code | `~/.claude.json` (inclusive `mcpServers` por projeto) e `~/.mcp.json` |
| Codex | `~/.codex/config.toml` (`[mcp_servers.<name>]`) |
| Gemini | `~/.gemini/settings.json` |
| OpenCode | `~/.config/opencode/opencode.json` e `opencode.jsonc` |
| Copilot | `~/.copilot/mcp-config.json` |

A verificação é somente leitura e não exibe valores de variáveis de ambiente, argumentos ou segredos literais. Servidores desativados (`disabled: true` ou `enabled: false`) e servidores remotos com `url` são ignorados. Um comando é reportado como ausente somente quando não pode ser resolvido no `PATH` atual; referências como `$NAME`, `${NAME}`, `${env:NAME}` e entradas de `env_vars` são reportadas quando não estão definidas no ambiente que executa `mestrion`. `${NAME:-fallback}` é tratado como definido.

Limitações: o Mestrion analisa os formatos JSON/JSONC comuns e o TOML em tabelas do Codex, não o esquema completo de cada agente nem todos os recursos de TOML. A verificação não valida credenciais, acesso à rede, argumentos dos servidores, configurações locais de projeto em diretórios arbitrários nem variáveis definidas apenas em arquivos de inicialização do shell. O doctor nunca edita configurações de MCP; corrija o arquivo indicado ou inicie o `mestrion` com as variáveis de ambiente necessárias.

## Verificar a inicialização ACP do agente

`mestrion doctor` informa os binários instalados, versões, arquivos de credenciais detectados e tamanhos estimados de backup. Para também verificar se os agentes instalados iniciam o protocolo ACP, execute:

```sh
mestrion doctor --acp
```

Adicione `--json` para receber o resultado `acp_initialization.status` de cada agente. Os status possíveis são `initialized`, `failed`, `timeout` e `not_installed`. O limite padrão é de cinco segundos por agente; use `--acp-timeout 10s` para alterá-lo (máximo de 30 segundos).

Essa verificação é opcional. Ela inicia o agente no modo ACP e envia apenas a solicitação de protocolo `initialize`; não cria uma sessão ACP nem grava a configuração do Mestrion. O resultado `failed` pode indicar que o processo do agente encerrou ou rejeitou a solicitação de inicialização. `timeout` indica que a inicialização não terminou dentro do limite configurado.

Se a inicialização falhar, confirme se o adaptador ACP do agente está instalado e atualizado; se necessário, execute o comando normal de login do agente. A verificação do doctor não valida o acesso à conta nem envia uma solicitação ao agente.
