package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/olljanat/windows-container-grant/hcsshim/security"
)

const (
	ContainerAdministratorSid = "S-1-5-93-2-1"
	ContainerUserSid          = "S-1-5-93-2-2"
)

func folderexists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	if os.IsNotExist(err) {
		return false
	}
	return true
}

func main() {
	var folder string
	flag.StringVar(&folder, "folder", "", "Folder to zap.")
	flag.Parse()
	if folder == "" {
		fmt.Println("Error: folder must be supplied")
		return
	}
	if folderexists(folder) {
		if err := security.GrantVmGroupAccess(folder, ContainerAdministratorSid); err != nil {
			log.Fatal(err)
		}
		if err := security.GrantVmGroupAccess(folder, ContainerUserSid); err != nil {
			log.Fatal(err)
		}
	} else {
		fmt.Println("ERROR: Folder does not exist")
	}
}
