package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
 CREATE TABLE email(id INTEGER PRIMARY KEY,type INTEGER,subject TEXT,from_address TEXT,
 reply_to TEXT,text TEXT,html TEXT,send_date TEXT,size INTEGER,attachments TEXT,spf_check INTEGER,dkim_check INTEGER);
 INSERT INTO email VALUES(1,0,'notice','User <sender@example.org>','[{"EmailAddress":"user@reply.example.org"}]',
 'plain','<p>Hello &amp; hi</p><a href="https://example.org/?token=hidden">Link</a>',
 NULL,55,'[{"Filename":"private.pdf"}]',1,0);
 INSERT INTO email VALUES(2,1,'test','','','text only',NULL,NULL,42,NULL,0,0);`)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "config.json")
	data, err := json.Marshal(map[string]string{"dbType": "sqlite", "dbDSN": path})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(cfg, data, 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.jsonl")
	if n, err := run(cfg, out, 0); err != nil || n != 2 {
		t.Fatalf("exported %d: %v", n, err)
	}
	if _, err = run(cfg, out, 0); err == nil {
		t.Fatal("existing file overwritten")
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var received, sent message
	if err = dec.Decode(&received); err != nil {
		t.Fatal(err)
	}
	if err = dec.Decode(&sent); err != nil {
		t.Fatal(err)
	}
	if received.ID != "1" || received.Direction != "received" || *received.From != "example.org" ||
		*received.Reply != "reply.example.org" || len(received.Links) != 1 || received.Links[0] != "example.org" ||
		*received.Attachments != 1 || !*received.SPF || *received.DKIM {
		t.Fatalf("unexpected metadata: %+v", received)
	}
	if sent.ID != "2" || sent.Body != "text only" || sent.Direction != "sent" || sent.SPF != nil || sent.DKIM != nil {
		t.Fatalf("unexpected sent message: %+v", sent)
	}
	if n, err := run(cfg, filepath.Join(dir, "one.jsonl"), 1); err != nil || n != 1 {
		t.Fatalf("single message count %d: %v", n, err)
	}
}
