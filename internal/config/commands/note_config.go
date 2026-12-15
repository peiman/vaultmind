package commands

import "github.com/peiman/vaultmind/.ckeletin/pkg/config"

// NoteGetMetadata defines the metadata for the note get command.
var NoteGetMetadata = config.CommandMetadata{
	Use:   "get <id-or-path>",
	Short: "Get a note's full content and metadata",
	Long: `Return full note content including frontmatter, body, headings, and blocks.
Use --frontmatter-only to omit body text.
Use --no-track when an observer needs to read without changing access history.

This is the canonical READ-ONE-NOTE-BY-ID path. It fires access tracking by
default (reinforcement signal for the activation-based ranking layer), so
prefer it over the Read tool when you want to read a vault note's body. Use
--no-track for an observer read that must not change access history. The
cleanest read path is the tracked one.

EXAMPLES

  vaultmind note get reference-current-context --vault vaultmind-identity
      Print the note's id+type+title header followed by the body inline.

  vaultmind note get reference-current-context --vault vaultmind-identity --json
      Same content, structured envelope. Use from scripts.

  vaultmind note get concept-act-r --vault vaultmind-vault --frontmatter-only
  vaultmind note get <id> --vaults ~/identity,~/desk,~/research   # an id from a federated ask
      Header + frontmatter only, no body. Use to inspect tags/related_ids.

PAIRS WELL WITH

  vaultmind ask "X" --pointers-only      # find the right id, then note get it
  vaultmind self                          # see what you've been touching`,
	ConfigPrefix: "app.note",
	FlagOverrides: map[string]string{
		"app.note.vault":            "vault",
		"app.note.vaults":           "vaults",
		"app.note.json":             "json",
		"app.note.frontmatter_only": "frontmatter-only",
		"app.note.no_track":         "no-track",
	},
}

// NoteOptions returns configuration options for note commands.
func NoteOptions() []config.ConfigOption {
	return []config.ConfigOption{
		{Key: "app.note.vault", DefaultValue: ".", Description: "Path to vault root", Type: "string"},
		{Key: "app.note.vaults", DefaultValue: "", Description: "Comma-separated vaults to look in; the note is read from the one that holds the id. An id held by more than one is an error naming them.", Type: "string"},
		{Key: "app.note.json", DefaultValue: false, Description: "Output in JSON format", Type: "bool"},
		{Key: "app.note.frontmatter_only", DefaultValue: false, Description: "Omit body, headings, blocks", Type: "bool"},
		{Key: "app.note.no_track", DefaultValue: false, Description: "Read without recording an access (for observers; the note's activation does not change)", Type: "bool"},
	}
}

func init() {
	config.RegisterOptionsProvider(NoteOptions)
}
