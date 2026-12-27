package entity

import (
	"strings"

	"github.com/galaco/bsp"
	entityLib "github.com/galaco/source-tools-common/entity"
	"github.com/galaco/vmf"
)

// LoadEntdata extracts entity data from the bsp
func LoadEntdata(file *bsp.File) ([]IEntity, error) {
	entdata, err := file.Entities()
	if err != nil {
		return nil, err
	}

	vmfEntityTree, err := parseEntdata(entdata)
	if err != nil {
		return nil, err
	}
	entityList := fromVmfNodeTree(vmfEntityTree.Unclassified)
	//for i := 0; i < entityList.Length(); i++ {
	//	targetScene.AddEntity(entityLib.CreateEntity(entityList.Get(i), fs))
	//}
	return entityList, nil
}

func parseEntdata(data string) (vmf.Vmf, error) {
	stringReader := strings.NewReader(data)
	reader := vmf.NewReader(stringReader)

	return reader.Read()
}

func fromVmfNodeTree(entityNodes vmf.Node) []IEntity {
	numEntities := len(*entityNodes.GetAllValues())

	entities := make([]IEntity, numEntities)
	entitiesList := entityLib.FromVmfNodeTree(entityNodes)

	for i := 0; i < entitiesList.Length(); i++ {
		entities[i] = NewEntityBaseFromLib(*entitiesList.Get(i))
	}

	return entities
}
