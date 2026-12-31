package main

import "strings"

// FlatRegion is one region with its parent's kind beside it: a type's
// regions, nested in the schema file, read depth-first as one list.
type FlatRegion struct {
	Region

	// Parent is the kind of the region this one is nested in, or empty at
	// the top level.
	Parent string
}

// Flatten returns the type's regions depth-first: each region, then the
// regions nested in it, in the order the schema file lists them.
func (t *Type) Flatten() []FlatRegion {
	var out []FlatRegion

	var walk func(regions []Region, parent string)

	walk = func(regions []Region, parent string) {
		for i := range regions {
			out = append(out, FlatRegion{Region: regions[i], Parent: parent})
			walk(regions[i].Regions, regions[i].Kind)
		}
	}

	walk(t.Regions, "")

	return out
}

// ReaderName returns the region's reader, which is text when it names none.
func (r *Region) ReaderName() string {
	if r.Reader == "" {
		return readerText
	}

	return r.Reader
}

// Skeleton returns the marker skeleton the type's schema implies: the pair
// for the table of contents when the core names one, then a pair for each
// required region, a nested region's pair inside its parent's.
func Skeleton(core *Core, t *Type) string {
	var b strings.Builder

	if core.TocMarker != "" {
		b.WriteString("<!--" + core.TocMarker + ":start-->\n<!--" + core.TocMarker + ":end-->\n")
	}

	var walk func(regions []Region)

	walk = func(regions []Region) {
		for i := range regions {
			if !regions[i].Required {
				continue
			}

			marker := "<!--" + core.MarkerPrefix + ":" + regions[i].Kind

			b.WriteString(marker + ":start-->\n")
			walk(regions[i].Regions)
			b.WriteString(marker + ":end-->\n")
		}
	}

	walk(t.Regions)

	return b.String()
}

// skeletonLines is Skeleton as a list of lines.
func skeletonLines(core *Core, t *Type) []string {
	return strings.Split(strings.TrimRight(Skeleton(core, t), "\n"), "\n")
}
