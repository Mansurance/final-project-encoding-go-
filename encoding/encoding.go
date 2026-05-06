package encoding

import (
	"encoding/json"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	// ниже реализуйте метод
	read, err := os.ReadFile(j.FileInput)
	if err != nil{
		return err
	}

	  json.Unmarshal(read, j.DockerCompose)
		
		YamlType, err := yaml.Marshal(j.DockerCompose)
		if err != nil{
			return err
		}

		err = os.WriteFile(j.FileOutput, YamlType, 0644)
		if err != nil{
		return err
	}
		
	return nil
}


// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// Ниже реализуйте метод
	read, err := os.ReadFile(y.FileInput)
	if err != nil{
		return err
	}

	yaml.Unmarshal(read, y.DockerCompose)
	
	JsonType, err := json.Marshal(y.DockerCompose)
	if err != nil{
			return err
	}
	err = os.WriteFile(y.FileOutput, JsonType, 0644)
		if err != nil{
		return err
	}

	return nil
}
