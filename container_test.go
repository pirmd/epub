package epub

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenUsesFirstRootfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editions.epub")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	entry, err := z.Create(containerPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte(`<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
		<rootfiles>
			<rootfile full-path="default/book.opf" media-type="application/oebps-package+xml"/>
			<rootfile full-path="alternate/book.opf" media-type="application/oebps-package+xml"/>
		</rootfiles>
	</container>`)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	book, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if book.rootfile != "default/book.opf" {
		t.Errorf("default package = %q, want default/book.opf", book.rootfile)
	}
}
