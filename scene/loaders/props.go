package loader

import (
	"fmt"
	"strings"
	"sync"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/console"
	"github.com/galaco/kero/framework/entity"
	"github.com/galaco/kero/framework/graphics"
	"github.com/galaco/kero/framework/graphics/mesh"
)

func LoadStaticProps(fs graphics.VirtualFileSystem, file *bsp.File) (map[string]*mesh.Model, []graphics.StaticProp) {
	propLump, err := file.StaticProps()
	if err != nil {
		console.PrintString(console.LevelError, fmt.Sprintf("Failed to read staticprops: %s", err))
		return map[string]*mesh.Model{}, nil
	}

	// Resolve each prop's model name from the dictionary
	modelNames := make([]string, len(propLump.Models))
	for idx := range propLump.Models {
		modelNames[idx], _ = propLump.Models[idx].Name()
	}
	propModelName := func(prop *lumps.StaticProp) (string, bool) {
		if int(prop.ModelIndex) >= len(modelNames) {
			return "", false
		}
		return modelNames[prop.ModelIndex], true
	}

	// Get StaticProp list to load
	propPaths := make([]string, 0)
	for idx := range propLump.Props {
		name, ok := propModelName(&propLump.Props[idx])
		if !ok {
			console.PrintString(console.LevelError, fmt.Sprintf("staticprop dictionary index out of range. id: %d", propLump.Props[idx].ModelIndex))
			continue
		}
		propPaths = append(propPaths, name)
	}
	propPaths = generateUniquePropList(propPaths)
	console.PrintString(console.LevelInfo, fmt.Sprintf("%d staticprops referenced", len(propPaths)))

	// Load Prop data
	propDictionary := asyncLoadProps(fs, propPaths)
	console.PrintString(console.LevelSuccess, fmt.Sprintf("%d staticprops loaded", len(propDictionary)))

	if len(propDictionary) != len(propPaths) {
		console.PrintString(console.LevelError, fmt.Sprintf("%d staticprops could not be loaded", len(propPaths)-len(propDictionary)))
	}

	//Transform to props to
	staticPropList := make([]graphics.StaticProp, 0)

	for idx := range propLump.Props {
		modelName, ok := propModelName(&propLump.Props[idx])
		if !ok {
			continue
		}
		if m, ok := propDictionary[modelName]; ok {
			staticPropList = append(staticPropList, *graphics.NewStaticProp(&propLump.Props[idx], propLump.LeafIndices, m))
		}
	}

	return propDictionary, staticPropList
}

func LoadEntityProps(fs graphics.VirtualFileSystem, entities []entity.IEntity) map[string]*mesh.Model {
	modelName := ""
	propPaths := make([]string, 0)
	for _, e := range entities {
		modelName = e.ValueForKey("model")
		if !strings.HasPrefix(modelName, graphics.BasePathModel) {
			continue
		}
		propPaths = append(propPaths, modelName)

		// Assumption is we've found a prop
	}
	propPaths = generateUniquePropList(propPaths)
	console.PrintString(console.LevelInfo, fmt.Sprintf("Entities referenced %d props", len(propPaths)))

	// Load Prop data
	propDictionary := asyncLoadProps(fs, propPaths)
	console.PrintString(console.LevelSuccess, fmt.Sprintf("%d dynamic props loaded", len(propDictionary)))

	if len(propDictionary) != len(propPaths) {
		console.PrintString(console.LevelError, fmt.Sprintf("%d dynamic could not be loaded", len(propPaths)-len(propDictionary)))
	}

	for idx, e := range entities {
		if strings.HasPrefix(e.Classname(), "prop_") {
			for propIndex, p := range propDictionary {
				if p.Id == e.ValueForKey("model") {
					entities[idx].AttachModel(propDictionary[propIndex])
					break
				}
			}
		}
	}

	return propDictionary
}

func generateUniquePropList(propList []string) (uniqueList []string) {
	list := map[string]bool{}
	for _, entry := range propList {
		if _, ok := list[entry]; !ok {
			list[entry] = true
			uniqueList = append(uniqueList, entry)
		}
	}

	return uniqueList
}

func asyncLoadProps(fs graphics.VirtualFileSystem, propPaths []string) map[string]*mesh.Model {
	propMap := map[string]*mesh.Model{}
	var propMapMutex sync.Mutex
	waitGroup := sync.WaitGroup{}

	asyncLoadProp := func(path string) {
		defer waitGroup.Done()
		// A malformed model can make the parser panic, with any value. Unrecovered, it would end the program.
		defer func() {
			if e := recover(); e != nil {
				console.PrintString(console.LevelError, fmt.Sprintf("Error loading prop '%s': %v", path, e))
			}
		}()
		prop, err := graphics.LoadProp(path, fs)
		if err != nil {
			console.PrintString(console.LevelError, fmt.Sprintf("Error loading prop '%s': %s", path, err.Error()))
			return
		}
		propMapMutex.Lock()
		propMap[path] = prop
		propMapMutex.Unlock()
	}

	waitGroup.Add(len(propPaths))
	for _, path := range propPaths {
		go asyncLoadProp(path)
	}
	waitGroup.Wait()

	return propMap
}
