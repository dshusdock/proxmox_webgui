package constants

import()

/* Be sure that the template you are trying to render contains the file 
   you are trying to render 
*/

const (
	BASE = "./ui/html/views/"
)

const (
	// BASE FILES
	FILE_BASE_TMPL = BASE + "base.tmpl"
	FILE_MAINVW_TMPL = BASE + "main_vw.tmpl"
	FILE_LAYOUT_TMPL = BASE + "layout.tmpl"
	FILE_HEADER_TMPL = BASE + "header.tmpl"
	FILE_LOGINVW_TMPL = BASE + "loginvw.tmpl"
	FILE_CREATEACCNTVW_TMPL = BASE + "createaccountvw.tmpl"
)

// /////////////Rendered File Map///////////////
const (
	RM_HOME = iota
	RM_HEADERVW
	RM_MAINVW
	RM_LOGINVW
	RM_CREATEACCNTVW	
	RM_NONE
)

type RenderedFileMap struct {
	HOME           		[]string
	HEADERVW			[]string
	MAINVW				[]string
	LOGINVW				[]string
	CREATEACCNTVW		[]string
	NONE           		[]string
}

func RENDERED_FILE_MAP() *RenderedFileMap {
	return &RenderedFileMap{
		HOME: []string{
			FILE_BASE_TMPL,
			FILE_MAINVW_TMPL,
			FILE_LAYOUT_TMPL,
			FILE_HEADER_TMPL,
	
			FILE_LOGINVW_TMPL,
			FILE_CREATEACCNTVW_TMPL,
	
			
			// "./ui/html/views/base.tmpl",
			// "./ui/html/views/layout.tmpl",
			// "./ui/html/views/header.tmpl",
			// "./ui/html/views/main_vw.tmpl",
			// "./ui/html/views/control-hdrvw.tmpl",
			// "./ui/html/views/tablevw.tmpl",
			// "./ui/html/views/queryvw.tmpl",
		},		
		HEADERVW: []string{
			FILE_HEADER_TMPL,
			
			//"./ui/html/views/header.tmpl",
		},
		MAINVW: []string{
			FILE_MAINVW_TMPL,
			
			FILE_LAYOUT_TMPL,
		

			// "./ui/html/views/layout.tmpl",
			// "./ui/html/views/main_vw.tmpl",
			// "./ui/html/views/sidenav.tmpl",
			// "./ui/html/views/control-hdrvw.tmpl",
			// "./ui/html/views/tablevw.tmpl",
			// "./ui/html/views/queryvw.tmpl",
		},
		LOGINVW: []string{
			FILE_BASE_TMPL,
			FILE_LAYOUT_TMPL,
			FILE_LOGINVW_TMPL,
		},
		CREATEACCNTVW: []string{
			FILE_BASE_TMPL,
			FILE_CREATEACCNTVW_TMPL,
		},
		NONE: []string{
			"",	
		},
	}
}

func GetRenderInfo(viewType int) RenderInfo{
	files := RENDERED_FILE_MAP()

	ri := RenderInfo{
		TemplateName: "",
		TemplateFiles: []string{},
	}

	switch viewType {
	case RM_HOME:
		ri.TemplateFiles = files.HOME
		ri.TemplateName = "base"
	
	case RM_HEADERVW:
		ri.TemplateFiles = files.HEADERVW
		ri.TemplateName = "header"
	case RM_MAINVW:
		ri.TemplateFiles = files.MAINVW
		ri.TemplateName = "main_vw"
	
	case RM_LOGINVW:
		ri.TemplateFiles = files.LOGINVW
		ri.TemplateName = "base"
	case RM_CREATEACCNTVW:
		ri.TemplateFiles = files.CREATEACCNTVW
		ri.TemplateName = "base"

	case RM_NONE:
		ri.TemplateFiles = files.NONE
		ri.TemplateName = ""	
	default:
		ri.TemplateFiles = files.HOME
		ri.TemplateName = "base"
	}

	return ri
}