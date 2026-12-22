package guardrails

import (
	"bufio"
	"fmt"
	"strings"
	"sync"
)

var permissionMu sync.Mutex


func RequestPermision(scanner *bufio.Scanner,name string,args map[string]any) bool{
	permissionMu.Lock()
	defer permissionMu.Unlock()
	fmt.Println("\n Permission requested")
	fmt.Println("Tool: ",name)
	fmt.Println("Arguments: ",args)
	fmt.Println("allow execution? [y/n]: ")
	
	if !scanner.Scan(){
		return  false
	}

	return  strings.EqualFold(strings.TrimSpace(scanner.Text()),"y")
}