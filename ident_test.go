package mssql

import "testing"

func TestFormatTableRef(t *testing.T) {
	cases := map[string]string{
		"T":               "[T]",
		"dbo.T":           "[dbo].[T]",
		"db.dbo.T":        "[db].[dbo].[T]",
		`[a.b].[c]]d]`:    "[a.b].[c]]d]",
		`"my schema"."t"`: "[my schema].[t]",
		"  dbo . T ":      "[dbo].[T]",
	}
	for in, want := range cases {
		got, err := FormatTableRef(in, "MSSQL_TABLE")
		if err != nil || got != want {
			t.Errorf("FormatTableRef(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "a.b.c.d", "a;drop", "a b", "[x", "t--"} {
		if _, err := FormatTableRef(bad, "MSSQL_TABLE"); err == nil {
			t.Errorf("FormatTableRef(%q) expected error", bad)
		}
	}
}

func TestParseTableParts(t *testing.T) {
	db, schema, table := ParseTableParts("[db].[dbo].[T]")
	if db != "db" || schema != "dbo" || table != "T" {
		t.Fatalf("got %q %q %q", db, schema, table)
	}
	db, schema, table = ParseTableParts("[dbo].[T]")
	if db != "" || schema != "dbo" || table != "T" {
		t.Fatalf("got %q %q %q", db, schema, table)
	}
	if CatalogPrefix("") != "" || CatalogPrefix("a]b") != "[a]]b]." {
		t.Fatalf("unexpected CatalogPrefix")
	}
}
