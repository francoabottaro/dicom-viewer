package library

import (
	"path"
	"path/filepath"
	"sort"
	"strings"

	"dicomviewer/internal/infra/filesystem"
)

const CatalogRoot = "folders"

type catalogFolder struct {
	Name string
	Path string
}

type CatalogTree struct {
	Children map[string][]string
	Folders  map[string]catalogFolder
	Images   map[string]int
	Parent   map[string]string
	matches  []string
}

func BuildCatalogTree(items []filesystem.Item, searching bool) CatalogTree {
	tree := CatalogTree{
		Children: make(map[string][]string), Folders: make(map[string]catalogFolder),
		Images: make(map[string]int, len(items)), Parent: make(map[string]string),
	}
	roots := make(map[string]bool)
	rootNames := make(map[string]int)
	for _, item := range items {
		if !roots[item.Root] {
			roots[item.Root] = true
			rootNames[filepath.Base(item.Root)]++
		}
	}
	root := catalogFolder{Name: "Todas las carpetas"}
	if len(roots) == 1 {
		root.Path = items[0].Root
		root.Name = filepath.Base(root.Path)
	}
	tree.Folders[CatalogRoot] = root
	for index, item := range items {
		parent := CatalogRoot
		if len(roots) > 1 {
			label := filepath.Base(item.Root)
			if rootNames[label] > 1 {
				label = item.Root
			}
			parent = tree.addFolder(parent, item.Root, ".", label)
		}
		name := filepath.ToSlash(item.Name)
		if item.Member != "" {
			name = path.Join(name, item.Member)
		}
		if dir := path.Dir(name); dir != "." {
			rel := ""
			for part := range strings.SplitSeq(dir, "/") {
				rel = path.Join(rel, part)
				parent = tree.addFolder(parent, item.Root, rel, part)
			}
		}
		key := item.RecordKey()
		tree.Children[parent] = append(tree.Children[parent], key)
		tree.Images[key] = index
		tree.Parent[key] = parent
		if searching {
			tree.matches = append(tree.matches, key)
		}
	}
	// Within each folder, retain the catalog's clinical ordering of the images.
	for _, ids := range tree.Children {
		sort.SliceStable(ids, func(i, j int) bool {
			first, a := tree.Folders[ids[i]]
			second, b := tree.Folders[ids[j]]
			return a && (!b || first.Name < second.Name)
		})
	}
	return tree
}

func (t CatalogTree) addFolder(parent, root, relative, label string) string {
	id := "folder\x00" + root + "\x00" + relative
	if _, exists := t.Folders[id]; !exists {
		t.Children[parent] = append(t.Children[parent], id)
		t.Folders[id] = catalogFolder{label, filepath.Join(root, filepath.FromSlash(relative))}
		t.Parent[id] = parent
	}
	return id
}
