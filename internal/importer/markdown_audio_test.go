package importer

import (
	"strings"
	"testing"
)

// A book's audiobook has its own state (0095): three frontmatter keys, and its
// reads are kept apart from the text reads, marked with their own format.
func TestMarkdownReadsTheAudiobookStateApartFromTheText(t *testing.T) {
	md := "---\ntitle: Dune\ntype: book\nstatus: completed\nreads: 2019 — 2019-04\n" +
		"audio_status: reading\naudio_progress: 60%\naudio_reads: 2026-05 —\n---\n\n> Fear is the mind-killer.\n"
	res, err := MarkdownAll(strings.NewReader(md))
	if err != nil {
		t.Fatal(err)
	}
	b := res[0].Book
	if b.Status != "completed" || b.AudioStatus != "reading" || b.AudioProgress != 60 {
		t.Fatalf("state = %q / %q / %d", b.Status, b.AudioStatus, b.AudioProgress)
	}
	if len(b.Reads) != 2 || b.Reads[0].Format != "" || b.Reads[1].Format != "audio" || b.Reads[1].Outcome != "open" {
		t.Fatalf("reads = %+v", b.Reads)
	}
}
