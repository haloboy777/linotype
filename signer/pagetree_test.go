package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"net/url"
	"testing"
	"time"
)

func treePDF(objs ...string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n")
	var off []int
	for i, o := range objs {
		off = append(off, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range off {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, x)
	return b.Bytes()
}

func TestInspectRefusesLyingPageTrees(t *testing.T) {
	const root, page = "<</Type/Catalog/Pages 2 0 R>>", "<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]>>"
	for name, pdf := range map[string][]byte{
		"huge count":  treePDF(root, "<</Type/Pages/Kids[3 0 R]/Count 4294967296000001>>", page),
		"loop":        treePDF(root, "<</Type/Pages/Kids[3 0 R 4 0 R]/Count 1>>", "<</Type/Pages/Parent 2 0 R/Kids[3 0 R]/Count 0>>", page),
		"hidden page": treePDF(root, "<</Type/Pages/Kids[3 0 R 5 0 R]/Count 1>>", "<</Type/Pages/Parent 2 0 R/Kids[4 0 R]/Count 0>>", page, page),
	} {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() { _, _, err := Inspect(pdf, 1); done <- err }()
			select {
			case err := <-done:
				if !errors.Is(err, errPageTree) {
					t.Fatalf("got %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("hangs")
			}
		})
	}
	nested := treePDF(root, "<</Type/Pages/Kids[3 0 R 4 0 R]/Count 2>>", "<</Type/Pages/Parent 2 0 R/Kids[5 0 R]/Count 1>>", page, page)
	if n, _, err := Inspect(nested, 2); n != 2 || err != nil {
		t.Fatalf("an honest nested tree: %d, %v", n, err)
	}
}

func TestPlacementRefusesNaN(t *testing.T) {
	for _, v := range []string{"NaN", "Inf", "-1", fmt.Sprint(math.MaxFloat64)} {
		if _, err := parsePlacement(url.Values{"page": {"1"}, "x": {v}, "y": {"1"}}); err == nil {
			t.Errorf("x=%s accepted", v)
		}
	}
}
