package constants

import (
	"log/slog"
	"reflect"
	"strings"
)

var APP_VIEWS = make (map[string]ViewDef)

type ViewDef struct {
	Views 		[]string
	BaseVals 	Bits
	Tmplt 		int
}

type BaseTemplateparams struct {
	Title 						string
	LoggedIn 					bool	
	DisplayLogin  				bool
	CreateAccount 				bool
	CreatAcctResponse 			bool
	MainTable	  				bool	
	HomeView					bool
}
 
type Bits uint32

const (
	BIT_LoggedIn Bits = 1 << iota
	BIT_DisplayLogin
	BIT_CreateAccount
	BIT_CreatAcctResponse
	BIT_MainTable
	BIT_HomeView
	BIT_NONE
)

func RegisterViewEntry(key string, val ViewDef) {
	APP_VIEWS[key] = val
}

func init() {	
	APP_VIEWS["state_change"] = ViewDef{Views: []string{"headervw", }, BaseVals: BIT_NONE, Tmplt: RM_NONE,}
	
	APP_VIEWS["loginvw"] = ViewDef{Views: []string{"basevw"},  BaseVals: BIT_NONE, Tmplt: RM_HOME,}
	APP_VIEWS["loginvw_btn_CreateAccount"] = ViewDef{Views: []string{"basevw"},  BaseVals: BIT_CreateAccount, Tmplt: RM_HOME,}
	APP_VIEWS["loginvw_btn_Login"] = ViewDef{Views: []string{"basevw", "headervw"},  BaseVals: BIT_NONE, Tmplt: RM_HOME,}

	
	APP_VIEWS["createacctvw_btn_Submit"] = ViewDef{Views: []string{"basevw"},  BaseVals: BIT_CreateAccount, Tmplt: RM_HOME,}
	APP_VIEWS["createacctvw_btn_OK"] = ViewDef{Views: []string{"basevw"},  BaseVals: BIT_CreateAccount, Tmplt: RM_HOME,}

	APP_VIEWS["headervw_btn_Home"] = ViewDef{Views: []string{"headervw"}, BaseVals: BIT_NONE, Tmplt: RM_MAINVW,}
	APP_VIEWS["headervw_btn_Logout"] = ViewDef{Views: []string{"headervw"}, BaseVals: BIT_NONE, Tmplt: RM_HOME,}
}

func GetBaseTemplateObj(b Bits) *BaseTemplateparams{
	return SetBits(b)
}

func SetBits(bits Bits) *BaseTemplateparams {
	base := BaseTemplateparams{
		Title: "",
		LoggedIn: false,
		DisplayLogin: true,
		CreateAccount: false,
		CreatAcctResponse: false,		
		MainTable: false,		
		HomeView: false,
	}
 
	fType := reflect.TypeOf(base) 
    fVal := reflect.New(fType)

	slen := reflect.TypeOf(BaseTemplateparams{}).NumField()
	
	var x=0
	for i := 1; i < slen; i++ {
		//slog.Info(fType.Field(i).Index[0], fType.Field(i).Name, fVal.Elem().Field(i))
				
		if bits & (1 << x) > 0 {
			//if fVal.CanAddr() {
				//slog.Info("Bit On: ", i)
				fVal.Elem().Field(i).SetBool(true)
			//}
		} else {
			//if fVal.CanAddr() {
				//slog.Info("Bit Off: ", i)
				fVal.Elem().Field(i).SetBool(false)
			//}
		}
		x++
	}
	val := fVal.Elem().Interface().(BaseTemplateparams)

	return &val
}

func ExtractEventStr(str string) string {
	var subKey = ""

	// Find all keys matching the pattern "user_*"
	// pattern := regexp.MustCompile(`user_\d+`)
	for key := range APP_VIEWS {
		//slog.Info("Key: ", key)
		if strings.Compare(str, key) == 0 {
			slog.Debug("[View Definitions]: Found Key: ",  "value", key)
			return key
		}

		if strings.Contains(str, key) {
			slog.Debug("[View Definitions]: Found Key: ",  "value", key)
			subKey = key
		}
	}
	return subKey
}




