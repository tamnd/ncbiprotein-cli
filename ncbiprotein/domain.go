package ncbiprotein

import (
	"context"
	"fmt"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the ncbiprotein driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "ncbiprotein",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "ncbiprotein",
			Short:  "A command line for NCBI Protein sequences.",
			Long: `A command line for NCBI Protein.

ncbiprotein reads protein sequence records from the NCBI Protein database,
which contains over 1.6 billion sequences from SwissProt, PIR, PRF, PDB,
and translated CDS sequences from GenBank and RefSeq. No API key required.`,
			Site: "https://www.ncbi.nlm.nih.gov/protein/",
			Repo: "https://github.com/tamnd/ncbiprotein-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "search", Group: "read", List: true,
		Summary: "Search NCBI Protein by keyword (--limit, --start)",
		Args:    []kit.Arg{{Name: "query", Help: "search query (e.g. TP53 human, insulin)"}}}, searchProteins)

	kit.Handle(app, kit.OpMeta{Name: "protein", Group: "read", Single: true,
		Summary: "Get a single protein by numeric GI/UID or accession", URIType: "protein", Resolver: true,
		Args: []kit.Arg{{Name: "uid", Help: "NCBI protein UID or accession"}}}, getProtein)

	kit.Handle(app, kit.OpMeta{Name: "organism", Group: "read", List: true,
		Summary: "List proteins from an organism (--limit, --start)",
		Args:    []kit.Arg{{Name: "name", Help: "organism name (e.g. human, mouse, E.coli)"}}}, organismProteins)
}

// newClient builds the ncbiprotein client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type searchInput struct {
	Query  string  `kit:"arg"          help:"search query"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Start  int     `kit:"flag"         help:"offset for pagination"`
	Client *Client `kit:"inject"`
}

type proteinInput struct {
	UID    string  `kit:"arg"    help:"NCBI protein UID or accession"`
	Client *Client `kit:"inject"`
}

type organismInput struct {
	Name   string  `kit:"arg"          help:"organism name"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Start  int     `kit:"flag"         help:"offset for pagination"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func searchProteins(ctx context.Context, in searchInput, emit func(*Protein) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	proteins, _, err := in.Client.SearchAndFetch(ctx, in.Query, limit, in.Start)
	if err != nil {
		return err
	}
	for _, p := range proteins {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

func getProtein(ctx context.Context, in proteinInput, emit func(*Protein) error) error {
	p, err := in.Client.GetProtein(ctx, in.UID)
	if err != nil {
		return err
	}
	return emit(p)
}

func organismProteins(ctx context.Context, in organismInput, emit func(*Protein) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	// NCBI organism qualifier: "human[organism]"
	query := fmt.Sprintf("%s[organism]", in.Name)
	proteins, _, err := in.Client.SearchAndFetch(ctx, query, limit, in.Start)
	if err != nil {
		return err
	}
	for _, p := range proteins {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

// Classify turns any accepted input into the canonical (type, id).
// Any non-empty string is accepted as a protein UID or accession.
func (Domain) Classify(input string) (string, string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", "", errs.Usage("protein UID or accession required")
	}
	return "protein", s, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "protein":
		return fmt.Sprintf("https://www.ncbi.nlm.nih.gov/protein/%s", id), nil
	default:
		return "", errs.Usage("ncbiprotein has no resource type %q", t)
	}
}
