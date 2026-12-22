package tools

import "os"


func ReadFile(path string) (string,error){
	root,err:=os.OpenRoot(".")
	if err!=nil{
		return "",nil
	}

	defer root.Close()

	data,err:=root.ReadFile(path)

	if err!=nil{
		return "",err
	}

	return string(data),nil
}


