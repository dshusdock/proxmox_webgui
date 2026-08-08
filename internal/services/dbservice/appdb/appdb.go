package appdb

import (
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	DB "github.com/dshusdock/proxmox_webgui/internal/services/dbservice/tables"
	"github.com/dshusdock/proxmox_webgui/internal/services/libraries/ssh"
	"github.com/dshusdock/proxmox_webgui/internal/services/messagebus"
	u "github.com/dshusdock/proxmox_webgui/internal/services/utilitysvc"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"
)

func DBLoaderFromLocal(info con.DBLoaderInfo) error{
	
	slog.Info("DBLoaderFromLocal start...")
	
	messagebus.GetBus().Publish("Event:Poll", "DBLoaderFromLocal start...")

	///////////////////////////////////////////////////////
	// Sanity check to see if the allicat dirs are mounted
	messagebus.GetBus().Publish("Event:Poll", "Checking for allicat...")
	cmd := exec.Command("ls", "-l", "/mnt/allicatnasn1/allicat_inactive")
	output, err := cmd.Output()
    if err != nil {
		handleError("Failed to run command")
		return err
    }

	if strings.Contains(string(output), "a_amer_general") {
		slog.Info("allicat directories mounted")
		messagebus.GetBus().Publish("Event:Poll", "Allicat confirmed...")
	} else {
		handleError("allicat directories not mounted")
		return errors.New("allicat directories not mounted")
	}
	///////////////////////////////////////////////////////
	// Verify that the requested sql file exists
	messagebus.GetBus().Publish("Event:Poll", "Checking for SQL file...")	
	cmd = exec.Command("find", u.GroomAllicatStr(info.FileDir), "-name", info.SQLFileName)	
	err = cmd.Run()
    if err != nil {
		handleError("Failed to run find command")
		return err
    }
	messagebus.GetBus().Publish("Event:Poll", "SQL file found...")
	///////////////////////////////////////////////////////
	// Copy the file to /tmp	
	messagebus.GetBus().Publish("Event:Poll", "Copying file to /tmp...")
	cmd = exec.Command("cp", u.GroomAllicatStr(info.FileDir) + "/" + info.SQLFileName, "/tmp")
	err = cmd.Run()
	//output, err = cmd.Output()
	//fmt.Println(string(output))
	if err != nil {
		handleError("Failed to run copy command")
		return err
	}

	///////////////////////////////////////////////////////
	//gzip -d /tmp/" + p.DBLdrInfo.SQLFileName
	messagebus.GetBus().Publish("Event:Poll", "Uncompressing File...")
	cmd = exec.Command("gzip", "-d", "/tmp/"+info.SQLFileName) 
	err = cmd.Run()
	//output, err = cmd.Output()
	//fmt.Println(string(output))
	if err != nil {
		handleError("Failed to run gzip command")
		return err
	}

	///////////////////////////////////////////////////////
	// Create the database
	messagebus.GetBus().Publish("Event:Poll", "Creating Database...")
	cmd = exec.Command("/usr/bin/mysql", "-h"+info.TargetIP, "-udunkin", "-pdunkin123", "-e", " create database " + info.DBName)
	err = cmd.Run()
	if err != nil {
		handleError("Failed to run create database command")
		return err
	}
	
	///////////////////////////////////////////////////////
	// Load the database
	messagebus.GetBus().Publish("Event:Poll", "Loading Database...")
	err = loadDb2Mysql("dunkin", "dunkin123", info.TargetIP, info.DBName, "/tmp/" + strings.Split(info.SQLFileName, ".")[0] + ".sql")
	if err != nil {
		handleError("Failed to load database")
		return err
	}
	messagebus.GetBus().Publish("Event:Poll", "Database load successful...")
	slog.Info("Database loaded successfully.")

	str := strings.Split(info.SQLFileName, ".")[0] + ".sql"
	cmd = exec.Command("ls", "-lh", "/tmp/"+ str)
	output, err = cmd.Output()
	if err != nil {
		handleError("Failed to run command")
	}
	messagebus.GetBus().Publish("Event:Poll", string(output))
	time.Sleep(5 * time.Second)
	messagebus.GetBus().Publish("Event:Poll", "done")

	return nil
}

func handleError(str string) {
	slog.Error(str)
	messagebus.GetBus().Publish("Event:Poll", str)
	time.Sleep(5 * time.Second)
	messagebus.GetBus().Publish("Event:Poll", "done")
}

func loadDb2Mysql(user string, password string, host string, database string, dumpFile string) error{
    // MySQL credentials and database details
	slog.Debug("loadDb2Target start...")

    // Construct the MySQL import command
    cmd := exec.Command("mysql", "-u"+user, "-p"+password, "-h "+host, database)

    // Open the dump file
    file, err := os.Open(dumpFile)
    if err != nil {
        slog.Error("Error opening file:", err)
        return err
    }
    defer file.Close()

    // Set the command's stdin to the dump file
    cmd.Stdin = file

    // Run the command
    err = cmd.Run()
    if err != nil {
        slog.Error("Error running command:", err)
        return err
    }
	return nil
}

func DBLoaderFromTarget(info con.DBLoaderInfo) error{
	util := u.NewUtilitySvc()
	
	// Log into the database host and create a client
	client := ssh.NewSSHClient(info.SrcIP, info.SrcUser, info.SrcPassword)
	if client == nil {
		slog.Info("Failed to create client")
		return nil
	}

	
	cmd := util.CmdBuilder(u.DBLoadParams{CmdType: "find", DBLdrInfo: info})
	slog.Info(">>>>>>>>>>>Running cmd " + cmd + "<<<<<<<<<<<<<<")
	str, err := ssh.RunCommand(client, cmd)
	if err != nil {
		slog.Info("Failed to run command: ", "Error", err.Error())
		return err
	}

	// Verify that the file exists
	slog.Info(">>>>>>>>>>>Verifying file exists<<<<<<<<<<<<<<")
	if strings.Contains(str, info.SQLFileName) {
		slog.Info("File found")
	} else {
		slog.Info("File not found")
		return nil	
	}
    
	// Copy the file to /tmp
	cmd = util.CmdBuilder(u.DBLoadParams{CmdType: "copy", DBLdrInfo: info})
	slog.Info(">>>>>>>>>>>Copy file to tmp<<<<<<<<<<<<<< " + "\n" + cmd)
	_, err = ssh.RunCommand(client, cmd)
	if err != nil {
		slog.Info("Failed to run command: ", err.Error())
		return err
	}

	// Unzip the file if required
	cmd = util.CmdBuilder(u.DBLoadParams{CmdType: "unzip", DBLdrInfo: info})
	slog.Info(">>>>>>>>>>>Unzip if required<<<<<<<<<<<<<<" + "\n" + cmd)
	if info.UnzipRequired {
		_, err = ssh.RunCommand(client, cmd)
		if err != nil {
			slog.Info("Failed to run command" + err.Error())
		}
	}

	// Create the database
	cmd = util.CmdBuilder(u.DBLoadParams{CmdType: "createdb", DBLdrInfo: info})
	slog.Info(">>>>>>>>>>>Create the database<<<<<<<<<<<<<<" + "\n" + cmd)
	_, err = ssh.RunCommand(client, cmd)
	if err != nil {
		slog.Info("Failed to run command" + err.Error())
	}

	// Load the database
	cmd = util.CmdBuilder(u.DBLoadParams{CmdType: "loaddb", DBLdrInfo: info})
	slog.Info(">>>>>>>>>>>Load the database " + cmd + "<<<<<<<<<<<<<<")
	str, err = ssh.RunCommand(client, cmd)
	if err != nil {
		slog.Info("Failed to run command")
	}

	slog.Info("-->" + str)
	return nil
}

func PopulateUserMenuDefaultMap() error {
	slog.Info("Populating UserMenuDefaultMap...")
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Get all of the menu item ids
	menuItems := DB.NewIFC_MenuItems().GetItems()

	// Get all of the user ids
	userIds := DB.GetAllUserIds()

	// Clear out the UserMenuDefaultMap table
	_, err := db.Exec("DELETE FROM UserMenuDefaultMap")
	if err != nil {
		slog.Error("[PopulateUserMenuDefaultMap]: Error clearing UserMenuDefaultMap", "Error", err)
		return err
	}

	// Loop through the user id's and insert all the the menu item ids
	for _, userId := range userIds {
		for _, menuItem := range menuItems {
			_, err := db.Exec("INSERT INTO UserMenuDefaultMap(userid, menuItemsId) VALUES (?, ?)", userId, menuItem)
			if err != nil {
				slog.Error("[PopulateUserMenuDefaultMap]: Error inserting default menu map", "Error", err)
				return err
			}
		}
	}

	return nil
}