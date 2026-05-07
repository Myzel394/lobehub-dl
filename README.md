# lobehub-dl

A tiny, zero-dependency CLI tool built in Go to securely download and extract skill files directly from the LobeHub market into your dotagents setup.

It bypasses the official LobeHub CLI ecosystem, downloading only the raw `.agents/skills` standard files (`SKILL.md`, `references/`, `templates/`, `scripts/`) and ignoring marketplace metadata.

## Building the Tool

Since it is written in Go, you must have Go installed.

```bash
go build -o lobehub-dl
```

Move the binary to a directory in your PATH (e.g. `/usr/local/bin`):
```bash
mv lobehub-dl /usr/local/bin/
```

## Usage

You can provide either a direct skill identifier or a full URL to the skill on lobehub.com:

```bash
# Using a full URL
lobehub-dl https://lobehub.com/skills/strataga-claude-setup-expo-file-system-class-api-migration

# Using just the identifier
lobehub-dl strataga-claude-setup-expo-file-system-class-api-migration
```

### Options

* `--dest`: The target directory to extract the skill into. 
  * *Default*: `~/.agents/skills/<skill-identifier>`
* `--tool`: Automatically sets the destination to `~/.<tool>/skills/<skill-identifier>`. This makes it easy to install a skill directly for a specific agent/tool.
  * *Example*: `--tool claude` will install to `~/.claude/skills/<skill-identifier>`.
* `--help`: Show usage instructions.

### Examples

Extract to default directory (`~/.agents/skills/...`):
```bash
lobehub-dl strataga-claude-setup-expo-file-system-class-api-migration
```

Extract to a specific tool's skill folder (`~/.claude/skills/...`):
```bash
lobehub-dl --tool claude strataga-claude-setup-expo-file-system-class-api-migration
```

Extract to a custom arbitrary directory:
```bash
lobehub-dl --dest /tmp/my-skills strataga-claude-setup-expo-file-system-class-api-migration
```
