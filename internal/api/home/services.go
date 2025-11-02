package home

import "fmt"

func IndexService(name string) map[string]any {
	response := make(map[string]any)
	response["res"] = fmt.Sprintf("Ola Mundo, %s", name)
	return response
}
