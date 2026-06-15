package ncbiprotein

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testServer(t *testing.T, mux *http.ServeMux) (*httptest.Server, *Client) {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 0
	return srv, NewClient(cfg)
}

func TestSearch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/esearch.fcgi", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("db") != "protein" {
			http.Error(w, "wrong db", 400)
			return
		}
		json.NewEncoder(w).Encode(wireSearch{
			ESearchResult: struct {
				Count  string   `json:"count"`
				IDList []string `json:"idlist"`
			}{
				Count:  "47344947",
				IDList: []string{"2737873518", "2737873519", "2737873520"},
			},
		})
	})
	_, client := testServer(t, mux)
	ids, total, err := client.Search(context.Background(), "TP53 human", 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 47344947 {
		t.Errorf("total = %d, want 47344947", total)
	}
	if len(ids) != 3 {
		t.Errorf("len = %d, want 3", len(ids))
	}
	if ids[0] != "2737873518" {
		t.Errorf("ids[0] = %q, want 2737873518", ids[0])
	}
}

func TestFetchProteins(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/esummary.fcgi", func(w http.ResponseWriter, r *http.Request) {
		wp := wireProtein{
			UID:          "2737873518",
			Caption:      "O43272",
			Title:        "RecName: Full=Proline dehydrogenase 1, mitochondrial",
			Extra:        "gi|2737873518|sp|O43272.4|PROD_HUMAN",
			GI:           2737873518,
			CreateDate:   "2000/05/30",
			UpdateDate:   "2026/06/10",
			TaxID:        9606,
			Length:       600,
			MolType:      "aa",
			SourceDB:     "swiss_prot",
			Completeness: "complete",
		}
		wpBytes, _ := json.Marshal(wp)
		result := map[string]json.RawMessage{
			"uids":       json.RawMessage(`["2737873518"]`),
			"2737873518": wpBytes,
		}
		json.NewEncoder(w).Encode(map[string]any{"result": result})
	})
	_, client := testServer(t, mux)
	proteins, err := client.FetchProteins(context.Background(), []string{"2737873518"})
	if err != nil {
		t.Fatal(err)
	}
	if len(proteins) != 1 {
		t.Fatalf("len = %d, want 1", len(proteins))
	}
	p := proteins[0]
	if p.ID != "2737873518" {
		t.Errorf("ID = %q, want 2737873518", p.ID)
	}
	if p.Accession != "O43272" {
		t.Errorf("Accession = %q, want O43272", p.Accession)
	}
	if p.TaxID != 9606 {
		t.Errorf("TaxID = %d, want 9606", p.TaxID)
	}
	if p.Length != 600 {
		t.Errorf("Length = %d, want 600", p.Length)
	}
	if p.SourceDB != "swiss_prot" {
		t.Errorf("SourceDB = %q, want swiss_prot", p.SourceDB)
	}
}

func TestGetProtein(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/esummary.fcgi", func(w http.ResponseWriter, r *http.Request) {
		wp := wireProtein{UID: "42", Caption: "P04637", Title: "Cellular tumor antigen p53"}
		wpBytes, _ := json.Marshal(wp)
		result := map[string]json.RawMessage{
			"uids": json.RawMessage(`["42"]`),
			"42":   wpBytes,
		}
		json.NewEncoder(w).Encode(map[string]any{"result": result})
	})
	_, client := testServer(t, mux)
	p, err := client.GetProtein(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "42" {
		t.Errorf("ID = %q, want 42", p.ID)
	}
	if p.Accession != "P04637" {
		t.Errorf("Accession = %q, want P04637", p.Accession)
	}
}

func TestFetchProteinsEmpty(t *testing.T) {
	_, client := testServer(t, http.NewServeMux())
	proteins, err := client.FetchProteins(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if proteins != nil {
		t.Error("expected nil proteins for empty input")
	}
}
