package main

import (
	"errors"

	pdflib "github.com/digitorus/pdf"
)

var errPageTree = errors.New("this PDF's list of pages is damaged or contradicts itself, so it isn't safe to sign")

// countPages walks the page tree and checks that every /Count in it is true. PDF readers find page N
// in different ways, some by /Count and some by walking; when the two disagree, one reader shows a page
// another doesn't, and the signature could land on a page nobody saw. Loops and huge counts, which
// would hang or crash the signing library, fail here as well.
func countPages(root pdflib.Value) (int, error) {
	if root.Key("Type").Name() != "Pages" {
		return 0, errPageTree
	}
	visited := 0
	var walk func(node pdflib.Value, depth int) (int, error)
	walk = func(node pdflib.Value, depth int) (int, error) {
		if visited++; visited > 200000 || depth > 50 {
			return 0, errPageTree
		}
		switch node.Key("Type").Name() {
		case "Page":
			return 1, nil
		case "Pages":
			total := 0
			kids := node.Key("Kids")
			for i := 0; i < kids.Len(); i++ {
				n, err := walk(kids.Index(i), depth+1)
				if err != nil {
					return 0, err
				}
				total += n
			}
			if node.Key("Count").Int64() != int64(total) {
				return 0, errPageTree
			}
			return total, nil
		}
		return 0, errPageTree
	}
	return walk(root, 0)
}

// inherited reads a page attribute that may live on any parent in the page tree.
func inherited(page pdflib.Value, key string) pdflib.Value {
	v := page
	for i := 0; i < 64 && !v.IsNull(); i++ {
		if got := v.Key(key); !got.IsNull() {
			return got
		}
		v = v.Key("Parent")
	}
	return pdflib.Value{}
}
