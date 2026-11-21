package controllers

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"spurt-cms/models"
	storagecontroller "spurt-cms/storage-controller"

	"github.com/gin-gonic/gin"
	"github.com/spurtcms/auth"
	"github.com/spurtcms/blocks"
	"github.com/spurtcms/channels"
	chn "github.com/spurtcms/channels"
	forms "github.com/spurtcms/forms-builders"
	listing "github.com/spurtcms/listing"
	menu "github.com/spurtcms/menu"
	csrf "github.com/utrack/gin-csrf"
	"gorm.io/datatypes"
)

func GoTemplates(c *gin.Context) {
	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}
	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var (
		goTemplateList []menu.TblGoTemplates
		count          int
		err            error
		count2         int64
	)
	goTemplateList, count1, err := MenuConfig.GoTemplatesList(TenantId)
	if err != nil {
		fmt.Println(err)
	}
	count = int(count1)
	if count == 0 {
		goTemplateList, count2, err = MenuConfig.GoTemplatesList("")
		if err != nil {
			fmt.Println(err)
		}
		count = int(count2)
	}

	var modulenames []string
	moduleNameSet := make(map[string]struct{})

	for _, tpl := range goTemplateList {
		if tpl.TemplateModuleName != "" {
			if _, exists := moduleNameSet[tpl.TemplateModuleName]; !exists {
				modulenames = append(modulenames, tpl.TemplateModuleName)
				moduleNameSet[tpl.TemplateModuleName] = struct{}{}
			}
		}
	}

	go_template_default, _ := c.Get("go_template_default")
	webbanner, _ := c.Cookie("webbanner")
	if webbanner == "" {
		webbanner = "true"
	}
	ModuleName, _, _ := ModuleRouteName(c)
	translate, _ := TranslateHandler(c)

	c.HTML(200, "go_template.html", gin.H{
		"csrf":                csrf.GetToken(c),
		"modulenames":         modulenames, // always sorted!
		"webbanner":           webbanner,
		"Menu":                NewMenuController(c),
		"linktitle":           "Website",
		"translate":           translate,
		"title":               ModuleName,
		"goTemplateList":      goTemplateList,
		"count":               count,
		"go_template_default": go_template_default,
	})
}

func GoTemplateUpdate(c *gin.Context) {

	templateId, _ := strconv.Atoi(c.Param("id"))

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		userid := c.GetInt("userid")

		err := NewTeam.UpdateGoTemplate(templateId, userid, TenantId)
		if err != nil {
			fmt.Println(err)
		}

		c.SetCookie("get-toast", "Template Updated Successfully", 3600, "", "", false, false)
		c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
		c.Redirect(301, "/admin/website/")
	}
}

//Template edit Page//

func TemplateEditPage(c *gin.Context) {
	var (
		limt   int
		offset int
		filter menu.Filter
	)

	limit := c.Query("limit")

	pageno, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
	filter.Status = strings.Trim(c.DefaultQuery("status", ""), " ")
	filter.ToDate = strings.Trim(c.DefaultQuery("lastupdated", ""), " ")
	var filterflag bool
	if filter.Keyword != "" {
		filterflag = true
	} else if filter.ToDate != "" {

		filterflag = true
	} else if filter.Status != "" {

		filterflag = true
	} else {
		filterflag = false
	}

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	if pageno != 0 {
		offset = (pageno - 1) * limt
	}
	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	// webid, _ := strconv.Atoi(c.Param("id"))

	Websitedet, _ := MenuConfig.GetWebsiteById(0, TenantId)

	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	fmt.Println("templatedetailtemplatedetail", templatedetail)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	templatepagelist, count, err := MenuConfig.GetTemplatePageList(100, 0, filter, TenantId, 0)
	var pagelist []menu.TblTemplatePages

	for _, page := range templatepagelist {

		page.CreatedDate = page.CreatedOn.In(TZONE).Format(Datelayout)
		if !page.ModifiedOn.IsZero() {
			page.ModifiedDate = page.ModifiedOn.In(TZONE).Format(Datelayout)
		} else {
			page.ModifiedDate = page.CreatedOn.In(TZONE).Format(Datelayout)
		}

		// GetmenuNames, err := MenuConfig.GetMenusByPageId(page.Id, TenantId)

		// if err != nil {

		// 	fmt.Println(err)
		// }

		page.MenuNames = "/pages/" + page.Slug

		pagelist = append(pagelist, page)
	}

	fmt.Println("tenent idd", TenantId)

	StructureListResponse, err := MenuConfig.GetStructureData(TenantId)

	for i := range StructureListResponse {
		StructureListResponse[i].CreatedOnFormat =
			StructureListResponse[i].CreatedOn.In(TZONE).Format(Datelayout)
			
	}

	fmt.Println("StructureListResponse", StructureListResponse)

	if err != nil {

		fmt.Println(err)
	}
	baseurl := os.Getenv("BASE_URL")
	paginationendcount := len(pagelist) + offset
	paginationstartcount := offset + 1
	Previous, Next, PageCount, Page := Pagination(pageno, int(count), limt)

	template_name := strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_"))
	landingpagelist, _ := GetLandingPagesList(template_name)

	structureLandingSlugs := map[string]string{}
	for _, s := range StructureListResponse {
		structureLandingSlugs[strconv.Itoa(s.ID)] = GetStructureLandingPageSlug(s.ID, TenantId)
	}

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)
	Websitedet.DateString = Websitedet.ModifiedOn.In(TZONE).Format(Datelayout)
	url := os.Getenv("BASE_URL")
	c.HTML(200, "go_template_edit.html", gin.H{"Pagination": PaginationData{
		NextPage:     pageno + 1,
		PreviousPage: pageno - 1,
		TotalPages:   PageCount,
		TwoAfter:     pageno + 2,
		TwoBelow:     pageno - 2,
		ThreeAfter:   pageno + 3}, "csrf": csrf.GetToken(c), "baseurl": baseurl, "Searchtrue": filterflag, "Count": count, "Limit": limt, "templatepagelist": pagelist, "templatedetail": templatedetail, "web": Websitedet, "Menu": NewMenuController(c), "linktitle": "Website Page", "translate": translate, "title": ModuleName, "Paginationendcount": paginationendcount, "Previous": Previous, "Next": Next, "PageCount": PageCount, "CurrentPage": pageno, "Page": Page, "Filter": filter, "Paginationstartcount": paginationstartcount, "landingpagelist": landingpagelist, "Url": url, "StructureList": StructureListResponse, "structureLandingSlugs": structureLandingSlugs})

}

func GetStructureLandingPageSlug(structureId int, tenantId string) string {
	var slug string
	DB.Raw("SELECT COALESCE(landing_page_slug, '') FROM tbl_structures WHERE id = ? AND tenant_id = ? AND is_deleted = 0", structureId, tenantId).Scan(&slug)
	return slug
}

func SetStructureLandingPageSlug(structureId int, slug string, tenantId string) error {
	return DB.Exec("UPDATE tbl_structures SET landing_page_slug = ? WHERE id = ? AND tenant_id = ?", slug, structureId, tenantId).Error
}

// Template Add Page//
func AddPageInWebsite(c *gin.Context) {

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}
	var editpage bool
	var mode string
	pageid, _ := strconv.Atoi(c.Param("id"))

	if pageid != 0 {

		editpage = true

		mode = "edit"
	} else {

		mode = "create"
	}
	// webid, _ := strconv.Atoi(c.Query("webid"))

	PageDetail, _ := MenuConfig.GetPageById(pageid, TenantId)

	// fmt.Println(PageDetail.PageDescription, "descriptionnnn")

	Websitedet, _ := MenuConfig.GetWebsiteById(0, TenantId)

	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	channelist, clerr := ChannelConfig.GetPermissionChannel(TenantId)
	if clerr != nil {
		ErrorLog.Printf("create Entry listchannel error: %s", clerr)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	var bytedata1 []byte

	var bytedata2 []byte

	var finalblocklist []blocks.TblBlock

	blocklist, _, err := BlockConfig.BlockList(0, 0, blocks.Filter{}, TenantId)

	if err != nil {
		fmt.Println("collection list", err)
	}

	for _, val := range blocklist {
		var first = val.FirstName
		var last = val.LastName
		var firstn = strings.ToUpper(first[:1])
		var lastn string
		if val.LastName != "" {
			lastn = strings.ToUpper(last[:1])
		}

		val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

		var Name = firstn + lastn
		val.NameString = Name

		tagname := strings.Split(val.TagValue, ",")

		val.TagValueArr = append(val.TagValueArr, tagname...)
		img := val.CoverImage
		imgcontain := "/image-resize?name="
		flag := strings.Contains(img, imgcontain)
		if !flag {
			val.CoverImage = "/image-resize?name=" + val.CoverImage
		}
		if val.ProfileImagePath != "" {
			userimg := val.ProfileImagePath
			imgflag := strings.Contains(userimg, imgcontain)
			if !imgflag {
				val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
			}
		}

		finalblocklist = append(finalblocklist, val)

	}

	data := map[string]interface{}{"data": finalblocklist}

	bytedata1, _ = json.Marshal(data)

	if permisison {

		endurl := os.Getenv("MASTER_BLOCKS_ENDPOINTURL")
		req, err := http.NewRequest("GET", endurl, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request: " + err.Error()})
			return
		}

		query := req.URL.Query()

		req.URL.RawQuery = query.Encode()
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		masterconnect := true

		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Println("Error connecting to master server:", err)
			masterconnect = false
		} else {
			defer resp.Body.Close()
		}

		var responseData ResponseData
		if masterconnect {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err == nil {
				fmt.Println("Error response:", err)
				resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				err = json.NewDecoder(resp.Body).Decode(&responseData)
				if err != nil {
					masterconnect = false
				}
			} else {
				masterconnect = false
			}
		}

		if !masterconnect {
			responseData = ResponseData{
				DefaultList:    []models.TblMstrBlocks{},
				AllList:        []models.TblMstrBlocks{},
				FinalblockList: []models.TblMstrBlocks{},
				BlockCount:     0,
			}
		}

		permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)
		if perr != nil {
			ErrorLog.Printf("block collection list authorization error: %s", perr)
			c.Redirect(301, "/403-page")
			return
		}
		if !permisison {

			ErrorLog.Printf("Block authorization error: %s", perr)
			c.Redirect(301, "/403-page")
			return
		}

		blockBannerValue, _ := c.Cookie("blockbanner")
		if blockBannerValue == "" {
			blockBannerValue = "true"
		}

		// fmt.Println(responseData.FinalblockList,"checkdata")
		data := map[string]interface{}{"data": responseData.FinalblockList}

		bytedata2, _ = json.Marshal(data)
	}
	selectedtype, _ := GetSelectedType()

	Formlist, _, _, err := FormConfig.FormBuildersList(100, 0, forms.Filter{}, TenantId, 3, 0, "", 0)
	publicFORMList := map[string]interface{}{"data": Formlist}
	publicFORMListbyte, _ := json.Marshal(publicFORMList)

	baseurl := os.Getenv("BASE_URL")

	urlpath := map[string]interface{}{"path": baseurl + "uploadb64image", "payload": "imagedata", "success": map[string]interface{}{"imagepath": "imagepath", "imagename": "imagename"}}

	newpath := os.Getenv("BASE_URL")

	ubyte, _ := json.Marshal(urlpath)

	fmt.Println("demonstration print")

	templatepagelist, _, err := MenuConfig.GetTemplatePageList(100, 0, menu.Filter{}, TenantId, 0)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	allTemplateInfos, _ := ReadYamlFile("websites/themes")
	WEBSITE_DATA_ID := os.Getenv("WEBSITE_DATA_ID")
	websiteId, _ := strconv.Atoi(WEBSITE_DATA_ID)
	website, _ := MenuConfig.GetWebsiteById(websiteId, TenantId)
	Template, err := MenuConfig.GetTemplateById(website.TemplateId, TenantId)

	custompagelist, _ := getCustomPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))
	BlockURL := os.Getenv("S3_ENDPOINT_URL")
	landingpagelist, _ := GetLandingPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))
	c.HTML(200, "go_template_addpage.html", gin.H{"csrf": csrf.GetToken(c), "custompagelist": custompagelist, "landingpagelist": landingpagelist, "channellist": channelist, "websitedetail": Websitedet, "pagelist": templatepagelist, "PageDetail": PageDetail, "editpage": editpage, "Storagepath": string(ubyte), "uploadurl": newpath, "StorageType": selectedtype.SelectedType, "blocks": string(bytedata1), "defaultblocks": string(bytedata2), "Mode": mode, "templatedetail": templatedetail, "Menu": NewMenuController(c), "linktitle": "Website", "translate": translate, "title": ModuleName, "publicdata": string(publicFORMListbyte), "BlockURL": BlockURL, "templatelist": allTemplateInfos, "TemplateName": Template.TemplateName}) // ✅ ADD THIS

}

func GetLandingPagesList(name string) ([]string, error) {

	basePath := "websites/themes/" + name + "/pages/landing-pages"

	entries, err := os.ReadDir(basePath)
	if err != nil {
		return nil, err
	}

	var pages []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		// only .html files
		if filepath.Ext(entry.Name()) == ".html" {
			pages = append(pages, entry.Name())
		}
	}

	return pages, nil
}

func getCustomPagesList(name string) ([]string, error) {
	basePath := "websites/themes/" + name + "/pages/static-pages"

	entries, err := os.ReadDir(basePath)
	if err != nil {
		return nil, err
	}

	var pages []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		// only .html files
		if filepath.Ext(entry.Name()) == ".html" {
			pages = append(pages, entry.Name())
		}
	}

	return pages, nil
}

//save page Name//

func SavePage(c *gin.Context) {

	structureid := c.PostForm("structureid")

	groupid, _ := strconv.Atoi(c.PostForm("group_id"))

	parentid, _ := strconv.Atoi(c.PostForm("parent_page_id"))

	strcID, _ := strconv.Atoi(structureid)

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}
	pagename := c.PostForm("page_name")
	userid := c.GetInt("userid")
	// webid, _ := strconv.Atoi(c.PostForm("webid"))
	pageid, _ := strconv.Atoi(c.PostForm("pageid"))
	pagedata := c.PostForm("pagedata")
	pagetype := c.PostForm("pagetype")
	pagepath := c.PostForm("pagepath")
	metatitle := c.PostForm("meta_title")
	metadesc := c.PostForm("meta_description")
	metakeywords := c.PostForm("meta_keywords")
	metaslug := c.PostForm("page_slug")
	fmt.Println(metaslug, "pageinfooo")
	var pagedet menu.TblTemplatePages

	var struturedetails menu.TblStructures
	var err error

	var slugname string

	slugname = strings.ToLower(strings.ReplaceAll(metaslug, " ", "-"))

	if pagetype == "block-page" {

		slugname = ""
	}

	// if slugname != "" {
	// 	flg, _ := ChannelConfig.CheckDupliateRoute(pageid, slugname, "Pages", TenantId)
	// 	if flg {
	// 		c.JSON(409, gin.H{"error": "slug already exists"})
	// 		return
	// 	}
	// }

	templatepagelist, _, err := MenuConfig.GetTemplatePageList(100, 0, menu.Filter{}, TenantId, 0)
	if pageid != 0 {

		pageinfo := menu.TblTemplatePages{
			Id:              pageid,
			Name:            pagename,
			TenantId:        TenantId,
			ModifiedBy:      userid,
			PageDescription: pagedata,
			GroupId:         groupid,
			// WebsiteId:       webid,
			Slug:            slugname,
			PageType:        pagetype,
			CustomPagePath:  pagepath,
			MetaTitle:       metatitle,
			MetaDescription: metadesc,
			MetaKeywords:    metakeywords,
			StructureId:     strcID,
			ParentId:        parentid,
		}
		pagedet, err = MenuConfig.EditTemplatePage(&pageinfo)
		if err != nil {
			fmt.Println(err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		if pagetype != "block-page" && pageinfo.Slug != "" {

			var routeinput chn.TblRouteSlugs
			routeinput.ProductId = pageinfo.Id
			routeinput.Slug = pageinfo.Slug
			routeinput.TenantId = TenantId
			routeinput.ModuleName = "Pages"
			routeinput.ModifiedBy = userid
			err := ChannelConfig.UpdateGenericRouteslug(routeinput)

			if err != nil {

				fmt.Println(err)
			}

		}

		struturedetails, err = MenuConfig.GetStructureDetailsBasedonId(strcID)
		if err != nil {
			fmt.Println(err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	} else {

		fmt.Println("savepageee pageid else", pageid)

		for _, value := range templatepagelist {
			value.OrderIndex = value.OrderIndex + 1

			_, err := MenuConfig.UpdatePageOrderIndex(value.OrderIndex, value.Id, userid, TenantId)
			fmt.Println("err", err)

		}

		pageinfo := menu.TblTemplatePages{
			Name:      pagename,
			TenantId:  TenantId,
			CreatedBy: userid,
			IsDeleted: 0,
			Status:    1,
			GroupId:   groupid,
			// WebsiteId:       webid,
			PageType:       pagetype,
			CustomPagePath: pagepath,
			MetaTitle:       metatitle,
			MetaDescription: metadesc,
			MetaKeywords:    metakeywords,
			Slug:            slugname,
			PageDescription: pagedata,
			OrderIndex:      1,
			StructureId:     strcID,
			ParentId:        parentid,
		}
		pagedet, err = MenuConfig.CreateTemplatePage(&pageinfo)
		if err != nil {
			fmt.Println(err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		struturedetails, err = MenuConfig.GetStructureDetailsBasedonId(strcID)
		if err != nil {
			fmt.Println(err)
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if pagetype != "block-page" {
			var routeinput chn.TblRouteSlugs
			routeinput.ProductId = pageinfo.Id
			routeinput.Slug = pageinfo.Slug
			routeinput.TenantId = TenantId
			routeinput.ModuleName = "Pages"
			routeinput.CreatedBy = userid
			_, err := ChannelConfig.CreateGenetricRouteslug(routeinput)

			if err != nil {

				fmt.Println(err)
			}
		}
	}
	fmt.Println("pagepage", pagedet)

	c.JSON(200, gin.H{"page": pagedet, "struturedetails": struturedetails})
}

//Delete Page

func DeletePage(c *gin.Context) {
	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	pageid, _ := strconv.Atoi(c.Param("id"))

	structureid, _ := strconv.Atoi(c.Query("structureid"))
	fmt.Println("structureidstructureid", structureid, "pageid", pageid)
	struturedetails, _ := MenuConfig.GetStructureDetailsBasedonId(structureid)
	userid := c.GetInt("userid")
	// webid := c.Query("webid")

	var url string
	// if pageno != "" {
	url = "/admin/website/pages/" + struturedetails.StructureSlug
	// } else {
	// 	url = "/admin/website/pages/"

	// }

	err := MenuConfig.DeletePage(pageid, userid, TenantId)

	err = ChannelConfig.DeleteGenericRouteslug("Pages", pageid, TenantId, userid)
	if err != nil {
		fmt.Println("Channel slug Delete Error : ", err)
	}

	if strings.Contains(fmt.Sprint(err), "given some values is empty") {
		ErrorLog.Printf("deletemenu mandatory field error: %s", perr)
		c.SetCookie("Alert-msg", "Pleaseenterthemandatoryfields", 3600, "", "", false, false)
		c.Redirect(301, url)
		return
	}

	if err != nil {
		ErrorLog.Printf("deletemenu error: %s", perr)
		c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
		c.Redirect(301, url)
		return
	}

	c.SetCookie("get-toast", "Page Deleted Successfully", 3600, "", "", false, false)
	c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
	c.Redirect(301, url)

}

//Status Change

func PageStatusChange(c *gin.Context) {

	pageid, _ := strconv.Atoi(c.PostForm("id"))

	fmt.Println(pageid, "pageiddd")
	userid := c.GetInt("userid")
	val, _ := strconv.Atoi(c.Request.PostFormValue("isactive"))

	permisison, perr := NewAuth.IsGranted("Website", auth.Update, TenantId)
	if perr != nil {
		ErrorLog.Printf("delete menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	flg, err := MenuConfig.PageStatusChange(pageid, val, userid, TenantId)

	if err != nil {
		ErrorLog.Printf("menu status change error: %s", perr)
		json.NewEncoder(c.Writer).Encode(flg)

	} else {
		json.NewEncoder(c.Writer).Encode(flg)
	}

}

//SEO Page

func Seo(c *gin.Context) {

	// webid, _ := strconv.Atoi(c.Query("webid"))

	seodetail, err := MenuConfig.SeoDetail(TenantId, 0)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	// if webid != 0 {
	// 	pages = true

	// }
	Websitedet, _ := MenuConfig.GetWebsiteById(0, TenantId)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)
	Websitedet.DateString = Websitedet.ModifiedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	c.HTML(200, "seo.html", gin.H{"csrf": csrf.GetToken(c), "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "webbanner": webbanner, "Menu": NewMenuController(c), "linktitle": "SEO", "translate": translate, "title": ModuleName, "seodetail": seodetail})

}

func SeoPage(c *gin.Context) {

	pagetitle := c.PostForm("pagetitle")

	pagedescription := c.PostForm("pagedescription")

	pagekeyword := c.PostForm("pagekeyword")

	storetitle := c.PostForm("storetitle")

	storedescription := c.PostForm("storedescription")

	storekeyword := c.PostForm("storekeyword")

	imagedata := c.PostForm("sitemapimage")

	webid := c.Query("webid")

	websiteid, _ := strconv.Atoi(c.Query("webid"))

	var url string

	if webid != "" && webid != "0" {

		url = "?webid=" + webid

	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		// REMOVED: var imageByte []byte  ← This was causing the error

		tenantDetails, err := NewTeam.GetTenantDetails(TenantId)
		if err != nil {
			ErrorLog.Printf("error get storage type error: %s", err)
		}

		// In your SeoPage function - imagedata section:
		tenantDetails, err = NewTeam.GetTenantDetails(TenantId)
		if err != nil {
			ErrorLog.Printf("error get storage type error: %s", err)
		}

		var imageName, imagePath string

		if imagedata != "" {
			// Check if it's XML or image
			if strings.Contains(imagedata, "data:application/xml") || strings.Contains(imagedata, "data:text/xml") {
				// XML processing
				imageName, imagePath, _, err = ConvertBase64toXML(imagedata, "seo")
			} else {
				// Image processing (original)
				imageName, imagePath, _, err = ConvertBase64toByte(imagedata, "seo")
			}

			if err != nil {
				ErrorLog.Printf("File processing error: %v", err)
				c.SetCookie("Alert-msg", "File processing failed", 3600, "", "", false, false)
				c.Redirect(301, "/admin/website/seo"+url)
				return
			}

			// Add tenant prefix
			imagePath = tenantDetails.S3FolderName + imagePath
		}

		seo := menu.TblGoTemplateSeo{
			PageTitle:        pagetitle,
			PageDescription:  pagedescription,
			PageKeyword:      pagekeyword,
			StoreTitle:       storetitle,
			StoreDescription: storedescription,
			StoreKeyword:     storekeyword,
			SiteMapName:      imageName,
			SiteMapPath:      imagePath,
			TenantId:         TenantId,
			WebsiteId:        websiteid,
		}

		if pagetitle != "" || storetitle != "" || imageName != "" {

			err := MenuConfig.SeoUpdate(seo)
			if err != nil {
				fmt.Println(err)
			}
			c.SetCookie("get-toast", "SEO Details Updated Successfully", 3600, "", "", false, false)
			c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)

		}

		c.Redirect(301, "/admin/website/seo"+url)

	}
}

func readXMLFile(filePath string) ([]byte, error) {
	xmlFilePath := strings.TrimSuffix(filePath, filepath.Ext(filePath)) + ".xml"

	// Check if XML file exists first
	if _, err := os.Stat(xmlFilePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("XML file not found: %s", xmlFilePath)
	}

	data, err := os.ReadFile(xmlFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read XML file %s: %w", xmlFilePath, err)
	}

	return data, nil
}

func storeXMLDataToDB(xmlData []byte, imageName string) error {
	// Example: Parse XML and store in your database
	var xmlDoc struct {
		XMLName xml.Name `xml:"image_metadata"`
		Width   int      `xml:"width"`
		Height  int      `xml:"height"`
		Title   string   `xml:"title"`
	}

	if err := xml.Unmarshal(xmlData, &xmlDoc); err != nil {
		return fmt.Errorf("failed to parse XML: %w", err)
	}

	// Replace with your actual DB logic:
	// db.Exec("INSERT INTO image_metadata (image_name, width, height, title) VALUES (?, ?, ?, ?)",
	//     imageName, xmlDoc.Width, xmlDoc.Height, xmlDoc.Title)

	log.Printf("Stored XML metadata for %s - Width: %d, Height: %d, Title: %s",
		imageName, xmlDoc.Width, xmlDoc.Height, xmlDoc.Title)

	return nil
}

//Settings Page

func Settings(c *gin.Context) {

	webid, _ := strconv.Atoi(c.Query("webid"))

	TENANTID := os.Getenv("TENANTID")

	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, webid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true

	}
	Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: Limit, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	website, _ := MenuConfig.GetWebsiteById(1, TENANTID)

	templatedet, _ := MenuConfig.GetTemplateById(website.TemplateId, website.TenantId)

	template_name := strings.ToLower(strings.ReplaceAll(templatedet.TemplateName, " ", "_"))

	goTemplateList, err := ReadYamlFileForWebsite("websites/themes", template_name)
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)
		c.AbortWithStatus(500)
	}

	HtmlTemplate := strings.Split(goTemplateList.HtmlTemplates, ",")

	c.HTML(200, "template_setting.html", gin.H{"csrf": csrf.GetToken(c), "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "webbanner": webbanner, "Menu": NewMenuController(c), "linktitle": "Setting", "translate": translate, "title": ModuleName, "settingsdetail": settingsdetail, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame})
}

func SettingPage(c *gin.Context) {

	siteName := c.PostForm("siteName")

	sitelogoimage := c.PostForm("sitelogoimage")

	sitelogoDlt := c.PostForm("sitelogoDlt")

	sitefaviconimage := c.PostForm("sitefaviconimage")

	sitefaviconDlt := c.PostForm("sitefaviconDlt")

	websiteInput := c.PostForm("websiteInput")

	templateId := c.Param("template")

	websiteid, _ := strconv.Atoi(os.Getenv("WEBSITE_DATA_ID"))

	channel_template_jsonData := c.PostForm("channel_template_data")

	social_media_jsonData := c.PostForm("social_media_data")

	Headerthame := c.PostForm("headertheme")

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		var imageName, imagePath, favimageName, favimagePath string

		var favimageByte []byte

		tenantDetails, err := NewTeam.GetTenantDetails(TenantId)
		if err != nil {
			ErrorLog.Printf("error get storage type error: %s", err)
		}

		if sitelogoDlt == "1" {
			imagePath = ""
			imageName = ""
		} else if sitelogoimage != "" {

			// imageName, imagePath, imageByte, _ = ConvertBase64toByte(sitelogoimage, "setting")

			// fmt.Println("imimim",imageName,imagePath)

			// imagePath = tenantDetails.S3FolderName + imagePath

			// uerr := storagecontroller.UploadCropImageS3(imageName, imagePath, imageByte)
			// if uerr != nil {
			//  c.SetCookie("Alert-msg", "ERRORAWScredentialsnotfound", 3600, "", "", false, false)
			//  c.Redirect(301, "/admin/website/setting"+url)
			//  return
			// }

			if strings.HasPrefix(sitelogoimage, "data:image") {
				imageName, imagePath, err = ConvertBase64(sitelogoimage, strings.TrimPrefix("storage/website", "/"))

				fmt.Println("imageName", imageName, "newimagepath", imagePath)

				if err != nil {
					ErrorLog.Printf("error get storage type error: %s", err)
				}
			} else {
				imagePath = sitelogoimage
				if len(imagePath) > 0 {
					parts := strings.Split(imagePath, "/")
					imageName = parts[len(parts)-1]
				}
			}

		}

		if sitefaviconDlt == "1" {

			favimageName = ""
			favimagePath = ""

		} else if sitefaviconimage != "" {

			if strings.HasPrefix(sitefaviconimage, "data:image") {

				favimageName, favimagePath, favimageByte, _ = ConvertBase64toByte(sitefaviconimage, "setting")

				favimagePath = tenantDetails.S3FolderName + favimagePath

				uerr := storagecontroller.UploadCropImageS3(favimageName, favimagePath, favimageByte)
				if uerr != nil {
					c.SetCookie("Alert-msg", "ERRORAWScredentialsnotfound", 3600, "", "", false, false)
					// c.Redirect(301, "/admin/browsetheme/templatesetting/"+templateId)

				}
			} else {
				favimagePath = sitefaviconimage
				if len(imagePath) > 0 {
					parts := strings.Split(imagePath, "/")
					favimageName = parts[len(parts)-1]
				}
			}
		}

		setting := menu.TblGoTemplateSettings{
			SiteName:        siteName,
			SiteLogo:        imageName,
			SiteLogoPath:    imagePath,
			SiteFavIcon:     favimageName,
			SiteFavIconPath: favimagePath,
			WebsiteUrl:      websiteInput,
			TenantId:        TenantId,
			WebsiteId:       websiteid,
			TemplateType:    datatypes.JSON([]byte(channel_template_jsonData)),
			SocialMediaLink: datatypes.JSON([]byte(social_media_jsonData)),
			HeaderThame:     Headerthame,
			TemplateID:      templateId,
		}

		webdata, err := MenuConfig.GetWebsiteById(websiteid, TenantId)
		if err != nil {
			ErrorLog.Printf("error getting website data: %s", err)
		}
		_, err = MenuConfig.GetTemplateById(webdata.TemplateId, TenantId)
		if err != nil {
			ErrorLog.Printf("error getting template data: %s", err)
		}

		// isTemplateProvided := channel_template_jsonData != "" &&
		//  channel_template_jsonData != "null" &&
		//  channel_template_jsonData != "[]"

		// isSociallinks := social_media_jsonData != "" &&
		//  social_media_jsonData != "null" &&
		//  social_media_jsonData != "[]"

		// if siteName != "" ||
		//  imageName != "" ||
		//  favimageName != "" ||
		//  websiteInput != "" ||
		//  isSociallinks ||
		//  isTemplateProvided ||
		//  Headerthame != "" {
		err = MenuConfig.SettingUpdate(setting)
		if err != nil {
			fmt.Println(err)
		}
		c.SetCookie("get-toast", "Settings Details Updated Successfully", 3600, "", "", false, false)
		c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
		// }
		c.Redirect(301, "/admin/browsetheme/templatesetting/"+templateId)

	}
}

func CheckDomainName(c *gin.Context) {

	subdomain := c.PostForm("subdomain")

	userid := c.GetInt("userid")

	err := NewTeamWP.CheckDomainName(subdomain, userid, TenantId)

	if err != nil {

		c.JSON(200, gin.H{"status": true})

		return
	}

	c.JSON(200, gin.H{"status": false})
}

//widget page functionality//

func WidgetsList(c *gin.Context) {

	var (
		limt   int
		offset int
		filter menu.Filter
	)

	limit := c.Query("limit")

	pageno, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
	filter.Status = strings.Trim(c.DefaultQuery("status", ""), " ")
	filter.ToDate = strings.Trim(c.DefaultQuery("lastupdated", ""), " ")
	var filterflag bool
	if filter.Keyword != "" || filter.ToDate != "" || filter.Status != "" {
		filterflag = true
	} else {
		filterflag = false
	}

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	if pageno != 0 {
		offset = (pageno - 1) * limt
	}

	webid, _ := strconv.Atoi(c.Query("webid"))

	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true

	}
	Websitedet, err := MenuConfig.GetWebsiteById(webid, TenantId)

	if Websitedet.Id == 0 {

		fmt.Println(err)
	}
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	Widgetlist, count, err := MenuConfig.GetWidgetList(limt, offset, menu.Filter{Keyword: filter.Keyword, Status: filter.Status, ToDate: filter.ToDate}, TenantId, webid)

	if err != nil {

		fmt.Println(err)
	}

	var AllWidgetList []menu.TblWidgets
	for _, widget := range Widgetlist {

		widget.CreatedDate = widget.CreatedOn.In(TZONE).Format(Datelayout)
		if !widget.ModifiedOn.IsZero() {
			widget.ModifiedDate = widget.ModifiedOn.In(TZONE).Format(Datelayout)
		} else {
			widget.ModifiedDate = widget.CreatedOn.In(TZONE).Format(Datelayout)
		}

		AllWidgetList = append(AllWidgetList, widget)
	}

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	c.HTML(200, "configure.html", gin.H{"csrf": csrf.GetToken(c), "Filter": filter, "Widgetlist": AllWidgetList, "Searchtrue": filterflag, "Count": count, "Limit": limt, "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "webbanner": webbanner, "Menu": NewMenuController(c), "linktitle": "Widgets", "translate": translate, "title": ModuleName})

}

func CreateWidget(c *gin.Context) {
	webid, _ := strconv.Atoi(c.Query("webid"))
	tempid, _ := strconv.Atoi(c.Query("tempid"))

	template, _ := MenuConfig.GetTemplateById(tempid, TenantId)
	templateName := template.TemplateName
	if templateName == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	webbanner, _ := c.Cookie("webbanner")
	if webbanner == "" {
		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}
	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool
	if webid != 0 {
		pages = true
	}
	Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)
	if err != nil {
		fmt.Println(err)
	}

	widgetid, _ := strconv.Atoi(c.Param("id"))

	var widgetdetail menu.TblWidgets
	var productids []string
	var action string
	if widgetid != 0 {
		action = "/admin/website/widgets/updatewidget"

		detail, product, err := MenuConfig.GetWidgetById(widgetid, TenantId)
		if err != nil {
			fmt.Println(err)
		}

		for _, val := range product {
			productids = append(productids, strconv.Itoa(val.ProductId))
		}
		if detail.Id != 0 {
			widgetdetail = detail
		}

	} else {
		action = "/admin/website/widgets/savewidget"
	}

	productIdsStr := strings.Join(productids, ",")

	channelist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: 100, Offset: 0, IsActive: true, TenantId: TenantId})
	Categorylist, _ := CategoryConfig.AllCategoriesWithSubList(TenantId)
	Entrylist, _, _, _ := ChannelConfig.ChannelEntriesList(chn.Entries{Status: "Published"}, TenantId)
	pagelist, _, _ := MenuConfig.GetTemplatePageList(100, 0, menu.Filter{Status: "Active"}, TenantId, webid)
	listinglist, _, _ := ListingConfig.ListingsList(100, 0, listing.Filter{}, TenantId)

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)
	translate, _ := TranslateHandler(c)

	templates, err := ReadYamlFile("websites/themes")
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, 1)
	if err != nil {
		fmt.Println(err)
	}

	var templateInfo TemplateInfo
	for _, t := range templates {
		if t.TemplateName == templateName {
			templateInfo = t
			break
		}
	}

	// ── AJAX: return JSON for edit widget data binding ───────────────────
	if c.GetHeader("X-Requested-With") == "XMLHttpRequest" {
		c.JSON(200, gin.H{
			"widgetdetail": widgetdetail,
			"productids":   productIdsStr,
			"action":       action,
			"templateid":   tempid, // FIX: include templateid so JS can sync templaId field
		})
		return
	}

	c.HTML(200, "configure.html", gin.H{
		"csrf":                 csrf.GetToken(c),
		"action":               action,
		"websitedetail":        Websitedet,
		"productids":           productIdsStr,
		"gotemplatepageheader": pages,
		"templatedetail":       templatedetail,
		"webbanner":            webbanner,
		"Menu":                 NewMenuController(c),
		"linktitle":            "Widgets",
		"translate":            translate,
		"title":                ModuleName,
		"Categorylist":         Categorylist,
		"channelist":           channelist,
		"listinglist":          listinglist,
		"Entrylist":            Entrylist,
		"pagelist":             pagelist,
		"widgetdetail":         widgetdetail,
		"settingsdetail":       settingsdetail,
		"templateInfo":         templateInfo,
		"templateid":           tempid,
	})
}

func SaveWidget(c *gin.Context) {

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	title := c.PostForm("title")

	longtitle := c.PostForm("long_title")

	position := c.PostForm("position")

	widget_slug := c.PostForm("widget_slug")

	sort_order, _ := strconv.Atoi(c.PostForm("sort_order"))

	status, _ := strconv.Atoi(c.PostForm("status"))

	productids := c.PostForm("productids")

	fmt.Println(productids, "productiddd", sort_order)

	product_type := c.PostForm("widget_type")

	metatitle := c.PostForm("meta_title")

	metadescription := c.PostForm("meta_description")

	metakeyword := c.PostForm("meta_keyword")

	templaId := c.PostForm("templaId")
	TemplateId, _ := strconv.Atoi(templaId)
	fmt.Println("TemplateIdTemplateId q:", TemplateId)

	widget_limit, _ := strconv.Atoi(c.PostForm("widget_limit"))

	userid := c.GetInt("userid")

	webid, _ := strconv.Atoi(c.Query("webid"))

	WidgetData := menu.TblWidgets{

		Title:           title,
		LongTitle:       longtitle,
		Slug:            widget_slug,
		Position:        position,
		SortOrder:       sort_order,
		Status:          status,
		WidgetType:      product_type,
		MetaTitle:       metatitle,
		MetaDescription: metadescription,
		MetaKeywords:    metakeyword,
		TenantId:        TenantId,
		CreatedBy:       userid,
		WebsiteId:       webid,
		ProductIds:      productids,
		WidgetLimit:     widget_limit,
		TemplateId:      TemplateId,
	}

	widgetid, _ := strconv.Atoi(c.PostForm("widget_id"))

	if widgetid != 0 {

		_, err := MenuConfig.UpdateWidget(&WidgetData, widgetid)

		if err != nil {

			fmt.Println(err)
		}

	} else {

		widget, err := MenuConfig.CreateWidget(&WidgetData)

		if err != nil {

			fmt.Println(err)
		}

		fmt.Println(widget, "widget")
	}

	pageno := c.Query("page")

	var url string
	if pageno != "" {
		// url = "/admin/website/widgets/?webid=" + c.Query("webid") + "&?page=" + pageno
		url = "/admin/browsetheme/configure/" + strconv.Itoa(TemplateId)
	} else {
		// url = "/admin/website/widgets/?webid=" + c.Query("webid")
		url = "/admin/browsetheme/configure/" + strconv.Itoa(TemplateId)

	}

	c.SetCookie("get-toast", "Widget Created Successfully", 3600, "", "", false, false)
	c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
	c.Redirect(301, url)

}

func DeleteWidget(c *gin.Context) {
	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	widgetid, _ := strconv.Atoi(c.Param("id"))

	pageno := c.Query("page")
	userid := c.GetInt("userid")

	webdataid := os.Getenv("WEBSITE_DATA_ID")
	webdataids, _ := strconv.Atoi(webdataid)
	WebSiteData, _ := MenuConfig.GetWebsiteById(webdataids, TenantId)
	tempid := strconv.Itoa(WebSiteData.TemplateId)

	var url string

	err := MenuConfig.DeleteWidgetById(widgetid, userid, TenantId)

	if strings.Contains(fmt.Sprint(err), "given some values is empty") {
		ErrorLog.Printf("deletemenu mandatory field error: %s", perr)
		c.SetCookie("Alert-msg", "Pleaseenterthemandatoryfields", 3600, "", "", false, false)
		c.Redirect(301, url)
		return
	}

	if err != nil {
		ErrorLog.Printf("deletemenu error: %s", perr)
		c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
		c.Redirect(301, url)
		return
	}
	if pageno != "" {
		url = "/admin/browsetheme/configure/" + tempid
	} else {
		url = "/admin/browsetheme/configure/" + tempid
	}

	c.SetCookie("get-toast", "Widget Deleted Successfully", 3600, "", "", false, false)
	c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
	c.Redirect(301, url)

}

//Status Change

func WidgetStatusChange(c *gin.Context) {

	widgetid, _ := strconv.Atoi(c.PostForm("id"))

	fmt.Println(widgetid, "widgetiddd")
	userid := c.GetInt("userid")
	val, _ := strconv.Atoi(c.Request.PostFormValue("isactive"))

	permisison, perr := NewAuth.IsGranted("Website", auth.Update, TenantId)
	if perr != nil {
		ErrorLog.Printf("delete menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	flg, err := MenuConfig.WidgetStatusChange(widgetid, val, userid, TenantId)

	if err != nil {
		ErrorLog.Printf("menu status change error: %s", perr)
		json.NewEncoder(c.Writer).Encode(flg)

	} else {
		json.NewEncoder(c.Writer).Encode(flg)
	}

}

func CheckPageName(c *gin.Context) {

	pageid, _ := strconv.Atoi(c.PostForm("pageid"))

	name := c.PostForm("page_name")

	websiteid, _ := strconv.Atoi(c.PostForm("webid"))

	permisison, perr := NewAuth.IsGranted("Website", auth.Read, TenantId)
	if perr != nil {
		ErrorLog.Printf("page check name authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("page authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		flg, err := MenuConfig.CheckPageNameIsExits(pageid, name, websiteid, TenantId)

		if err != nil {
			ErrorLog.Printf("page checkname error: %s", err)
			json.NewEncoder(c.Writer).Encode(false)
			return
		}

		json.NewEncoder(c.Writer).Encode(flg)

	}

}
func UpdatePagesOrder(c *gin.Context) {

	var orderData []menu.OrderItem
	err := json.Unmarshal([]byte(c.Request.PostFormValue("orderData")), &orderData)
	if err != nil {
		fmt.Println(err)
	}

	userid := c.GetInt("userid")

	merr := MenuConfig.UpdatePagesOrder(orderData, userid, TenantId)

	if merr != nil {
		fmt.Println(merr)
	}

	c.JSON(200, true)
}

//clone page

func ClonePage(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	structureID, _ := strconv.Atoi(c.Query("structureid"))
	groupID, _ := strconv.Atoi(c.Query("groupid"))
	parentid, _ := strconv.Atoi(c.Query("parentid"))
	fmt.Println("Structure ID:", structureID)

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)

	if perr != nil {
		ErrorLog.Printf("Website authorization error :%s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Website authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}

	pagedetails, _ := MenuConfig.GetPageById(id, TenantId)

	CloneCount := pagedetails.CloneCount + 1

	page := menu.TblTemplatePages{
		Id:         pagedetails.Id,
		CloneCount: CloneCount,
	}

	cerr := MenuConfig.CloneCountUpdate(page)
	if cerr != nil {

		ErrorLog.Printf("channel Type error: %s", cerr)
	}

	var Count string

	if pagedetails.CloneCount != 0 {

		Count = "(" + strconv.Itoa(pagedetails.CloneCount) + ")"

	}
	var slugname string

	slugname = strings.ToLower(strings.ReplaceAll("Clone of "+pagedetails.Name+Count, " ", "-"))

	if pagedetails.PageType == "block-page" {

		slugname = ""
	}
	templatepagelist, _, err := MenuConfig.GetTemplatePageList(100, 0, menu.Filter{}, TenantId, pagedetails.WebsiteId)

	if err != nil {

		fmt.Println(err)
	}
	if permisison {

		userid := c.GetInt("userid")

		if pagedetails.ParentId == 0 {

			for _, value := range templatepagelist {
				value.OrderIndex = value.OrderIndex + 1

				_, err := MenuConfig.UpdatePageOrderIndex(value.OrderIndex, value.Id, userid, TenantId)

				if err != nil {
					fmt.Println("err", err)
				}
			}
		}
		pageinfo := menu.TblTemplatePages{
			Name:            "Clone of " + pagedetails.Name + Count,
			TenantId:        TenantId,
			CreatedBy:       userid,
			IsDeleted:       0,
			Status:          1,
			WebsiteId:       pagedetails.WebsiteId,
			PageType:        pagedetails.PageType,
			CustomPagePath:  pagedetails.CustomPagePath,
			MetaTitle:       pagedetails.MetaTitle,
			MetaDescription: pagedetails.MetaDescription,
			MetaKeywords:    pagedetails.MetaKeywords,
			Slug:            slugname,
			PageDescription: pagedetails.PageDescription,
			ParentId:        parentid,
			StructureId:     structureID,
			GroupId:         groupID,
			OrderIndex:      1,
		}
		pagedet, err := MenuConfig.CreateTemplatePage(&pageinfo)

		if pagedetails.PageType != "block-page" {
			var routeinput chn.TblRouteSlugs
			routeinput.ProductId = pagedet.Id
			routeinput.Slug = pagedet.Slug
			routeinput.TenantId = TenantId
			routeinput.ModuleName = "Pages"
			routeinput.CreatedBy = userid
			_, err := ChannelConfig.CreateGenetricRouteslug(routeinput)

			if err != nil {

				fmt.Println(err)
			}
		}
		if err != nil {
			c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
			c.SetCookie("Alert-msg", "alert", 3600, "", "", false, false)
			return
		}
		StructureDetails, _ := MenuConfig.GetStructureDetailsBasedonId(structureID)

		c.SetCookie("get-toast", "Collection Cloned Successfully", 3600, "", "", false, false)
		c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
		c.Redirect(301, "/admin/website/pages/"+StructureDetails.StructureSlug)

	}
}

// =================Brand Page Functionality========================
func Brand(c *gin.Context) {

	webid, _ := strconv.Atoi(c.Query("webid"))

	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, webid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true

	}
	Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: Limit, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	goTemplateList, err := ReadYamlFile("websites/themes")
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)

	}

	HtmlTemplate := strings.Split(goTemplateList[0].HtmlTemplates, ",")

	baseurl := os.Getenv("BASE_URL")
	baseurl = strings.TrimPrefix(baseurl, "https://")
	baseurl = strings.TrimPrefix(baseurl, "http://")
	baseurl = strings.TrimSuffix(baseurl, "/")

	c.HTML(200, "brand.html", gin.H{"csrf": csrf.GetToken(c), "baseurl": baseurl, "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "Menu": NewMenuController(c), "linktitle": "Brand", "translate": translate, "title": ModuleName, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame, "settingsdetail": settingsdetail, "webbanner": webbanner})
}

// =================Brand Page Functionality========================
//
//	func Brand(c *gin.Context) {
//		c.HTML(200, "brand.html", gin.H{"csrf": csrf.GetToken(c), "linktitle": "Setting"})
//	}
func Setup(c *gin.Context) {
	webid, _ := strconv.Atoi(c.Query("webid"))

	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, webid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {
		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true
	}

	Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {
		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: Limit, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	goTemplateList, err := ReadYamlFile("websites/themes")
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)
	}

	var HtmlTemplate []string
	for _, t := range goTemplateList {
		if t.TemplateName == templatedetail.TemplateName {
			for _, tmpl := range strings.Split(t.HtmlTemplates, ",") {
				cleaned := strings.TrimSpace(tmpl)
				if cleaned != "" {
					HtmlTemplate = append(HtmlTemplate, cleaned)
				}
			}
			break
		}
	}

	baseurl := os.Getenv("BASE_URL")
	baseurl = strings.TrimPrefix(baseurl, "https://")
	baseurl = strings.TrimPrefix(baseurl, "http://")
	baseurl = strings.TrimSuffix(baseurl, "/")

	c.HTML(200, "setup.html", gin.H{"csrf": csrf.GetToken(c), "baseurl": baseurl, "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "Menu": NewMenuController(c), "linktitle": "Setup", "translate": translate, "title": ModuleName, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame, "settingsdetail": settingsdetail, "webbanner": webbanner})
}

// ====social media link update
func SocialmediaLink(c *gin.Context) {

	webid, _ := strconv.Atoi(c.Query("webid"))
	fmt.Println("webidwebidwebidwebid:", webid)

	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, webid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true

	}
	Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	fmt.Println("WebsitedetWebsitedetWebsitedetWebsitedet:", Websitedet)
	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: Limit, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	goTemplateList, err := ReadYamlFile("websites/themes")
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)

	}

	HtmlTemplate := strings.Split(goTemplateList[0].HtmlTemplates, ",")

	baseurl := os.Getenv("BASE_URL")
	baseurl = strings.TrimPrefix(baseurl, "https://")
	baseurl = strings.TrimPrefix(baseurl, "http://")
	baseurl = strings.TrimSuffix(baseurl, "/")

	c.HTML(200, "social_media.html", gin.H{"csrf": csrf.GetToken(c), "baseurl": baseurl, "websitedetail": Websitedet, "gotemplatepageheader": pages, "templatedetail": templatedetail, "Menu": NewMenuController(c), "linktitle": "SocialMedia", "translate": translate, "title": ModuleName, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame, "settingsdetail": settingsdetail, "webbanner": webbanner})
}

// latest

func Templatesetting(c *gin.Context) {
	// =====================================
	tempid := c.Param("template")
	websiteid, _ := strconv.Atoi(os.Getenv("WEBSITE_DATA_ID"))
	// websiteid, _ := strconv.Atoi(c.Query("website_id"))

	var (
		limt   int
		offset int
		filter menu.Filter
	)

	limit := c.Query("limit")

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	pageno, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
	filter.Status = strings.Trim(c.DefaultQuery("status", ""), " ")
	filter.ToDate = strings.Trim(c.DefaultQuery("lastupdated", ""), " ")
	var filterflag bool
	if filter.Keyword != "" {
		filterflag = true
	} else {
		filterflag = false
	}

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	if pageno != 0 {
		offset = (pageno - 1) * limt
	}
	fmt.Println("filterflagfilterflagfilterflag:", filterflag)
	// ==================================

	settingsdetail, err := MenuConfig.SettingDetailBasedONTemp(tempid, TenantId, websiteid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool
	webid := 0
	if webid != 0 {
		pages = true

	}
	// Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	tempidInt, _ := strconv.Atoi(tempid)
	templatedetail, err := MenuConfig.GetTemplateById(tempidInt, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: 0, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	template_name := strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_"))

	goTemplateList, err := ReadYamlFileForWebsite("websites/themes", template_name)
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)
		c.AbortWithStatus(500)
	}

	HtmlTemplate := strings.Split(goTemplateList.HtmlTemplates, ",")

	websitelist, _, err := MenuConfig.WebsiteList(limt, offset, menu.Filter{Keyword: filter.Keyword}, TenantId)

	baseurl := os.Getenv("BASE_URL")
	baseurl = strings.TrimPrefix(baseurl, "https://")
	baseurl = strings.TrimPrefix(baseurl, "http://")
	baseurl = strings.TrimSuffix(baseurl, "/")
	host := c.Request.Host
	isLocal := false
	var data menu.TblWebsite

	var FinalwebsiteList []menu.TblWebsite

	for _, val := range websitelist {
		val.CreatedDate = val.CreatedOn.In(TZONE).Format(Datelayout)
		if !val.ModifiedOn.IsZero() {
			val.DateString = val.ModifiedOn.In(TZONE).Format(Datelayout)
		} else {
			val.DateString = val.CreatedOn.In(TZONE).Format(Datelayout)
		}
		if strings.Contains(host, "localhost") {
			val.Subdomain = "http://" + val.Name + "." + baseurl
		} else {
			val.Subdomain = "https://" + val.Name + "." + baseurl
		}
		FinalwebsiteList = append(FinalwebsiteList, val)
		data = val
	}

	tabActive := "templatesetting"
	// c.HTML(200, "templatesetting.html", gin.H{"csrf": csrf.GetToken(c), "baseurl": baseurl, "gotemplatepageheader": pages, "templateInfo": templatedetail, "Menu": NewMenuController(c), "linktitle": "Template setting", "translate": translate, "title": ModuleName, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame, "settingsdetail": settingsdetail, "webbanner": webbanner, "tabactive": tabActive, "web": FinalwebsiteList, "data": data, "isLocal": isLocal})

	websiteInfo, _ := MenuConfig.GetWebsiteById(websiteid, TenantId)
	websiteInfo.CreatedDate = websiteInfo.CreatedOn.In(TZONE).Format(Datelayout)
	if !websiteInfo.ModifiedOn.IsZero() {
		websiteInfo.DateString = websiteInfo.ModifiedOn.In(TZONE).Format(Datelayout)
	} else {
		websiteInfo.DateString = websiteInfo.CreatedOn.In(TZONE).Format(Datelayout)
	}

	websiteInfo.TemplateName = templatedetail.TemplateName
	data.TemplateName = templatedetail.TemplateName

	UserDetails, _, _ := NewTeam.GetUserById(websiteInfo.CreatedBy, []int{})

	c.HTML(200, "templatesetting.html", gin.H{
		"hideConfigBtn":        true,
		"csrf":                 csrf.GetToken(c),
		"baseurl":              baseurl,
		"gotemplatepageheader": pages,
		"templateInfo":         templatedetail, // for tab links {{.templateInfo.Id}}
		"templatedetail":       templatedetail, // for commonheader image/desc
		"web":                  websiteInfo,    // single object — fixes commonheader fields
		"data":                 data,           // for {{.data.CreatedDate}} etc
		"UserDetails":          UserDetails,    // for {{.UserDetails.Username}}
		"Menu":                 NewMenuController(c),
		"linktitle":            "Template setting",
		"translate":            translate,
		"title":                ModuleName,
		"HtmlTemplate":         HtmlTemplate,
		"channelslist":         channelslist,
		"TemplateTypeJSON":     string(settingsdetail.TemplateType),
		"sociallink":           string(settingsdetail.SocialMediaLink),
		"headerthame":          settingsdetail.HeaderThame,
		"settingsdetail":       settingsdetail,
		"webbanner":            webbanner,
		"tabactive":            tabActive,
		"websitelist":          FinalwebsiteList,
		"isLocal":              isLocal,
	})
}


func Blocksetting(c *gin.Context) {
	
	templateName := c.Param("template")
	fmt.Println("Selected Template:", templateName)

	templateID, err := strconv.Atoi(templateName)
	if err != nil {
		log.Println("invalid template id:", err)
		c.Redirect(301, "/403-page")
		return
	}

	templatedetail, err := MenuConfig.GetTemplateById(templateID, TenantId)
	if err != nil {
		log.Println("template detail error:", err)
	}

	//  FORMAT THE DATE
	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	var (
		filter blocks.Filter
		limt   int
		offset int
	)

	filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
	filter.TemplateName = templatedetail.TemplateName
	 
	permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)

	if perr != nil {
		ErrorLog.Printf("block collection list authorization error: %s", perr)
	}

	if perr != nil {
		ErrorLog.Printf("block authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		type BlockView struct {
			blocks.TblBlock
			Status string
		}

		blockBannerValue, _ := c.Cookie("blockbanner")

		if blockBannerValue == "" {
			blockBannerValue = "true"
		}
		BlockConfig.DataAccess = c.GetInt("dataaccess")
		BlockConfig.UserId = c.GetInt("userid")

		limit := c.Query("limit")
		pageno, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
		filter.Channelid = (c.Query("id"))
		channelid, _ := strconv.Atoi(filter.Channelid)

		var filterflag string
		if filter.Keyword != "" {
			filterflag = "true"
		} else if filter.Channelid != "" {
			filterflag = "ftrue"
		} else {
			filterflag = "false"
		}

		if limit == "" {
			limt = Limit
		} else {
			limt, _ = strconv.Atoi(limit)
		}
		if pageno != 0 {
			offset = (pageno - 1) * limt
		}

		var finalblocklist []BlockView

		//  FETCH BLOCKS WHERE template_name = templatedetail.TemplateName
		blocklist, blockcount, err := BlockConfig.BlockList(limt, offset, blocks.Filter(filter), TenantId)
		if err != nil {
			log.Println("block list error:", err)
		}

		for _, val := range blocklist {
			
			var first = val.FirstName
			var last = val.LastName
			var firstn = strings.ToUpper(first[:1])
			var lastn string
			if val.LastName != "" {
				lastn = strings.ToUpper(last[:1])
			}

			val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

			var Name = firstn + lastn
			val.NameString = Name

			tagname := strings.Split(val.TagValue, ",")

			val.TagValueArr = append(val.TagValueArr, tagname...)
			// if val.CoverImage != "" {
        	//    val.CoverImage = val.CoverImage
    		// }
			img := val.CoverImage
			imgcontain := "/image-resize?name="
			flag := strings.Contains(img, imgcontain)
			if !flag {
				val.CoverImage = "/image-resize?name=" + val.CoverImage
			}
			if val.ProfileImagePath != "" {
				userimg := val.ProfileImagePath
				imgflag := strings.Contains(userimg, imgcontain)
				if !imgflag {
					val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
				}
			}
			//  if val.CoverImage != "" {
        	// 	imgcontain := "/image-resize?name="
        	// 	if !strings.Contains(val.CoverImage, imgcontain) {
            // 		val.CoverImage = imgcontain + val.CoverImage
        	// 	}
    		// }
			// if val.CoverImage != "" {
   			//  val.CoverImage = os.Getenv("Image_CDN_URL") + val.CoverImage
			// }
			status := "Inactive"
			if val.IsActive == 1 {
				status = "Active"
			}

			newBlock := BlockView{
				TblBlock: val,
				Status:   status,
			}
			finalblocklist = append(finalblocklist, newBlock)
		}

		channelslist, _, err := ChannelConfig.ListChannel(chn.Channels{IsActive: false, CreateOnly: true, TenantId: TenantId})

		var finalChannelList []channels.Tblchannel

		for _, chnList := range channelslist {
			chnid := strconv.Itoa(chnList.Id)
			_, blockcount, err := BlockConfig.CollectionList(blocks.Filter{}, TenantId, chnid)
			if err != nil {
				log.Println("collection list", err)
			}
			chnList.EntriesCount = int(blockcount)
			finalChannelList = append(finalChannelList, chnList)
		}

		taglist, _ := BlockConfig.TagList(blocks.Filter(filter), TenantId)

		if err != nil {
			log.Println("collection list", err)
		}

		var paginationendcount = len(blocklist) + offset
		paginationstartcount := offset + 1
		Previous, Next, PageCount, Page := Pagination(pageno, int(blockcount), limt)
		menu := NewMenuController(c)
		ModuleName, TabName, _ := ModuleRouteName(c)
		translate, _ := TranslateHandler(c)
		var active string
		storagetype, err := GetSelectedType()

		if err != nil {
			fmt.Printf("blocklist getting storagetype error: %s", err)
		}

		//  GET WEBSITE DATA (Same as Templatesetting)
		websiteid, _ := strconv.Atoi(os.Getenv("WEBSITE_DATA_ID"))
		websiteInfo, _ := MenuConfig.GetWebsiteById(websiteid, TenantId)
		websiteInfo.CreatedDate = websiteInfo.CreatedOn.In(TZONE).Format(Datelayout)
		if !websiteInfo.ModifiedOn.IsZero() {
			websiteInfo.DateString = websiteInfo.ModifiedOn.In(TZONE).Format(Datelayout)
		} else {
			websiteInfo.DateString = websiteInfo.CreatedOn.In(TZONE).Format(Datelayout)
		}
		websiteInfo.TemplateName = templatedetail.TemplateName
		UserDetails, _, _ := NewTeam.GetUserById(websiteInfo.CreatedBy, []int{})

		//  PASS ALL COMMONHEADER DATA
		c.HTML(200, "blockslist.html", gin.H{
			"hideConfigBtn":        true,
			"Menu":                 menu,
			"Pagination": PaginationData{
				NextPage:     pageno + 1,
				PreviousPage: pageno - 1,
				TotalPages:   PageCount,
				TwoAfter:     pageno + 2,
				TwoBelow:     pageno - 2,
				ThreeAfter:   pageno + 3,
			},
			"TemplateName":         templatedetail.TemplateName,
			"templateid":           templateName,
			"templatedetail":       templatedetail,
			"web":                  websiteInfo,
			"UserDetails":          UserDetails,
			"channellist":          channelslist,
			"blockBannerValue":     blockBannerValue,
			"chnid":                channelid,
			"channelist":           finalChannelList,
			"channel":              channelslist,
			"Count":                blockcount,
			"SearchTrues":          filterflag,
			"linktitle":            ModuleName,
			"Limit":                limt,
			"UserId":               c.GetInt("userid"),
			"Previous":             Previous,
			"Page":                 Page,
			"Next":                 Next,
			"PageCount":            PageCount,
			"CurrentPage":          pageno,
			"Paginationendcount":   paginationendcount,
			"Paginationstartcount": paginationstartcount,
			"StorageType":          storagetype.SelectedType,
			"Filter":               filter,
			"title":                ModuleName,
			"csrf":                 csrf.GetToken(c),
			"Blocklist":            finalblocklist,
			"Active":               active,
			"Taglist":              taglist,
			"TabName":              TabName,
			"translate":            translate,
		})
	}
}

func CreateBlockbrowser(c *gin.Context) {
	permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)

	if perr != nil {
		ErrorLog.Printf("block collection list authorization error: %s", perr)
	}

	if perr != nil {
		ErrorLog.Printf("block authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		BlockConfig.DataAccess = c.GetInt("dataaccess")
		BlockConfig.UserId = c.GetInt("userid")

		var premium int

		var (
			imageByte []byte
			err       error
		)

		premium, _ = strconv.Atoi(c.PostForm("premiumvalue"))
		chennelname := c.PostForm("chennelname")
		channelids := c.PostForm("channelids")
		templatename := c.PostForm("template_name")

		//  ADD THIS LINE: Get Template ID from the form
		// templateID, _ := strconv.Atoi(c.PostForm("template_id"))

		imagedata := c.PostForm("coverimg")

		var imageName, imagePath string

		tenantDetails, tenanterr := NewTeam.GetTenantDetails(TenantId)

		if tenanterr != nil {
			fmt.Println(tenanterr)
		}
		var Image_CDN_URL string

		if imagedata != "" {
			imageName, imagePath, imageByte, err = ConvertBase64toByte(imagedata, "blocks")
			if err != nil {
				fmt.Println(err)
			}

			imagePath = tenantDetails.S3FolderName + imagePath
			Block_s3_Folder_Path := os.Getenv("Block_s3_Folder_Path")

			filePath := Block_s3_Folder_Path + imageName

			uerr := storagecontroller.UploadImageToS3(imageName, filePath, imageByte)
			if uerr != nil {
				c.SetCookie("Alert-msg", "ERRORAWScredentialsnotfound", 3600, "", "", false, false)
				c.Redirect(301, "/blocks")
			}
			Image_CDN_URL = os.Getenv("Image_CDN_URL")
			if strings.HasPrefix(filePath, "production/") {
				newPath := strings.TrimPrefix(filePath, "production/")
				Image_CDN_URL = Image_CDN_URL + newPath
			} else {
				newPath := strings.TrimPrefix(filePath, "development/")
				Image_CDN_URL = Image_CDN_URL + newPath
			}
			// uerr := storagecontroller.UploadCropImageS3(imageName, imagePath, imageByte)
			// if uerr != nil {
			// 	c.SetCookie("Alert-msg", "ERRORAWScredentialsnotfound", 3600, "", "", false, false)
			// 	c.Redirect(301, "/blocks")
			// }
		}
		// }

		//  ADD TemplateID & TemplateName to the struct if supported
		BlockCreate := blocks.BlockCreation{
			Title:        c.PostForm("title"),
			BlockContent: c.PostForm("html"),
			CoverImage:   imagePath,
			BlockUrl:     Image_CDN_URL,
			TenantId:     TenantId,
			Prime:        premium,
			CreatedBy:    c.GetInt("userid"),
			IsActive:     1,
			ChannelName:  chennelname,
			ChannelId:    channelids,
			TemplateName: templatename,
			
		}

		createblock, err := BlockConfig.CreateBlock(BlockCreate)

		if err != nil {
			ErrorLog.Printf("create block error: %s", err)
		}

		// blocks v0.0.71 swallows the GORM insert error and returns a zero-value
		// struct on failure, so a missing ID is the only reliable failure signal.
		if createblock.Id == 0 {
			ErrorLog.Printf("create block failed: no block id returned (title=%q template=%q)", c.PostForm("title"), templatename)
			c.JSON(500, gin.H{"error": "Failed to create block"})
			return
		}

		//  ADD THIS: Save Template ID to the database (if not supported in struct)
		// if createblock.Id != 0 && templateID != 0 {
		// 	DB.Table("tbl_blocks").Where("id = ?", createblock.Id).Update("template_id", templateID)
		// }

		collection := blocks.CreateCollection{
			UserId:   createblock.CreatedBy,
			BlockId:  createblock.Id,
			TenantId: TenantId,
		}

		err1 := BlockConfig.BlockCollection(collection)

		if err1 != nil {
			log.Println("collection list", err1)
		}

		tagname := c.PostForm("tag")

		tagnames := strings.Split(tagname, ",")

		for _, val := range tagnames {

			tag, err := BlockConfig.CheckTagName(val, TenantId)

			if err != nil {
				fmt.Println("tag name alreay exists:", tag)
			}

			if tag.TagTitle == "" {

				MstrTag := blocks.MasterTagCreate{
					TagTitle:  val,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				}

				createtags, err := BlockConfig.CreateMasterTag(MstrTag)

				if err != nil {
					fmt.Println("block err", err)
				}

				TagCreate := blocks.CreateTag{
					BlockId:   createblock.Id,
					TagId:     createtags.Id,
					TagName:   createtags.TagTitle,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				}

				err2 := BlockConfig.CreateTag(TagCreate)

				if err2 != nil {
					fmt.Println("block err", err)
				}

			} else {

				TagCreate := blocks.CreateTag{
					BlockId:   createblock.Id,
					TagId:     tag.Id,
					TagName:   tag.TagTitle,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				}

				err2 := BlockConfig.CreateTag(TagCreate)

				if err2 != nil {
					fmt.Println("block err", err)
				}

			}

			if err != nil {
				c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
				c.SetCookie("Alert-msg", "alert", 3600, "", "", false, false)
				c.JSON(500, gin.H{"Error": err})
			}

		}


		var filter blocks.Filter
		var finalblocklist []blocks.TblBlock

		blocklist, _, err := BlockConfig.BlockList(0, 0, blocks.Filter(filter), TenantId)

		if err != nil {
			fmt.Println("collection list", err)
		}

		for _, val := range blocklist {
			var first = val.FirstName
			var last = val.LastName
			var firstn = strings.ToUpper(first[:1])
			var lastn string
			if val.LastName != "" {
				lastn = strings.ToUpper(last[:1])
			}

			val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

			var Name = firstn + lastn
			val.NameString = Name

			tagname := strings.Split(val.TagValue, ",")

			val.TagValueArr = append(val.TagValueArr, tagname...)
			img := val.CoverImage
			imgcontain := "/image-resize?name="
			flag := strings.Contains(img, imgcontain)
			if !flag {
				val.CoverImage = "/image-resize?name=" + val.CoverImage
			}
			if val.ProfileImagePath != "" {
				userimg := val.ProfileImagePath
				imgflag := strings.Contains(userimg, imgcontain)
				if !imgflag {
					val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
				}
			}

			finalblocklist = append(finalblocklist, val)
		}

		if err != nil {
			fmt.Println("collection list", err)
		}

		data := map[string]interface{}{"data": finalblocklist}

		bytedata1, _ := json.Marshal(data)

		c.JSON(200, gin.H{"blocks": string(bytedata1)})
		// templateName := c.Param("template")
		// c.Redirect(302, "/admin/browsetheme/blocksetting/"+templateName)
		// return

	}
}

func EditBlockbrowser(c *gin.Context) {

	//get values from html from data
	id, _ := strconv.Atoi(c.Query("id"))

	permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)

	if perr != nil {
		ErrorLog.Printf("Block authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Block authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}
	Image_CDN_URL := os.Getenv("Image_CDN_URL")
	Block_s3_Folder_Path := os.Getenv("Block_s3_Folder_Path")

	if permisison {

		blocklist, err := BlockConfig.BlockEdit(id, TenantId)
		blocklist.FolderPath = Block_s3_Folder_Path

		if strings.HasPrefix(blocklist.FolderPath, "production/") {
			newPath := strings.TrimPrefix(blocklist.FolderPath, "production/")
			blocklist.Cdn = Image_CDN_URL + newPath
		} else {
			newPath := strings.TrimPrefix(blocklist.FolderPath, "development/")
			blocklist.Cdn = Image_CDN_URL + newPath
		}

		//update block details

		if err != nil {
			ErrorLog.Printf("block details error: %s", err)

		} else {

			c.JSON(200, blocklist)
		}

	}

}

func UpdateBlockbrowser(c *gin.Context) {

	permission, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("authorization error: %s", perr)
	}

	if !permission {
		c.Redirect(301, "/403-page")
		return
	}

	imagedata := c.PostForm("coverimg")

	chennelname := c.PostForm("chennelname")
	channelids := c.PostForm("channelids")
	templatename := c.PostForm("template_name")

	var Image_CDN_URL string = ""
	var imageName, imagePath string
	var (
		imageByte []byte
		err       error
	)

	tenantDetails, tenanterr := NewTeam.GetTenantDetails(TenantId)
	if tenanterr != nil {
		fmt.Println(tenanterr)
	}

	// ---- Fix: check if imagedata is a new base64 upload or an existing CDN URL ----
	isNewImage := imagedata != "" && !strings.HasPrefix(imagedata, "http")

	if isNewImage {
		// New image uploaded as base64 — process and upload to S3
		imageName, imagePath, imageByte, err = ConvertBase64toByte(imagedata, "blocks")
		if err != nil {
			fmt.Println(err)
		}

		imagePath = tenantDetails.S3FolderName + imagePath
		Block_s3_Folder_Path := os.Getenv("Block_s3_Folder_Path")

		filePath := Block_s3_Folder_Path + imageName

		uerr := storagecontroller.UploadImageToS3(imageName, filePath, imageByte)
		if uerr != nil {
			c.SetCookie("Alert-msg", "ERRORAWScredentialsnotfound", 3600, "", "", false, false)
			c.Redirect(301, "/blocks")
		}
		Image_CDN_URL = os.Getenv("Image_CDN_URL")
		if strings.HasPrefix(filePath, "production/") {
			newPath := strings.TrimPrefix(filePath, "production/")
			Image_CDN_URL = Image_CDN_URL + newPath
		} else {
			newPath := strings.TrimPrefix(filePath, "development/")
			Image_CDN_URL = Image_CDN_URL + newPath
		}

	} else if strings.HasPrefix(imagedata, "http") {
		// Existing CDN URL sent back — preserve it as-is, no re-upload needed
		Image_CDN_URL = imagedata
	}


	premium, _ := strconv.Atoi(c.PostForm("premiumvalue"))
	isactive, _ := strconv.Atoi(c.PostForm("isactive"))
	id, _ := strconv.Atoi(c.PostForm("blockid"))

	BlockCreate := blocks.BlockCreation{
		Title:        c.PostForm("title"),
		BlockContent: c.PostForm("html"),
		CoverImage:   imagePath,
		BlockUrl:     Image_CDN_URL,
		TenantId:     TenantId,
		Prime:        premium,
		ModifiedBy:   c.GetInt("userid"),
		IsActive:     isactive,
		ChannelName:  chennelname,
		ChannelId:    channelids,
		TemplateName: templatename,
	}

	err = BlockConfig.UpdateBlock(id, BlockCreate)
	if err != nil {
		log.Println("block update error:", err)
	}

	deletetag := c.PostForm("deletetag")
	if deletetag != "" {
		for _, deltag := range strings.Split(deletetag, ",") {
			tagname := strings.TrimSpace(deltag)
			_ = BlockConfig.DeleteTags(id, tagname, TenantId)
		}
	}

	tagname := c.PostForm("tag")
	if tagname != "" {

		for _, val := range strings.Split(tagname, ",") {

			trimmedTag := strings.TrimSpace(val)

			tag, _ := BlockConfig.CheckTagName(trimmedTag, TenantId)

			if tag.TagTitle == "" {

				createdTag, _ := BlockConfig.CreateMasterTag(blocks.MasterTagCreate{
					TagTitle:  trimmedTag,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				})

				_ = BlockConfig.CreateTag(blocks.CreateTag{
					BlockId:   id,
					TagId:     createdTag.Id,
					TagName:   createdTag.TagTitle,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				})

			} else {

				_ = BlockConfig.CreateTag(blocks.CreateTag{
					BlockId:   id,
					TagId:     tag.Id,
					TagName:   trimmedTag,
					TenantId:  TenantId,
					CreatedBy: c.GetInt("userid"),
				})
			}
		}
	}

	// ✅ Fetch Updated Blocks
	blocklist, _, _ := BlockConfig.BlockList(0, 0, blocks.Filter{}, TenantId)

	var finalblocklist []blocks.TblBlock

	for _, val := range blocklist {

		val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

		if val.CoverImage != "" && !strings.Contains(val.CoverImage, "/image-resize") {
			val.CoverImage = "/image-resize?name=" + val.CoverImage
		}

		if val.ProfileImagePath != "" && !strings.Contains(val.ProfileImagePath, "/image-resize") {
			val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
		}

		finalblocklist = append(finalblocklist, val)
	}

	data, _ := json.Marshal(map[string]interface{}{
		"data": finalblocklist,
	})

	c.JSON(200, gin.H{
		"blocks": string(data),
	})
}

func DeleteBlockbrowser(c *gin.Context) {

	permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)

	if perr != nil {
		ErrorLog.Printf("block authorization error: %s", perr)
	}

	if perr != nil {
		ErrorLog.Printf("block authorization error: %s", perr)
		c.Redirect(301, "/403-page")
		return
	}

	if permisison {

		id, _ := strconv.Atoi(c.Query("id"))

		BlockConfig.UserId = c.GetInt("userid")

		err := BlockConfig.RemoveBlock(id, TenantId)

		if err != nil {
			// c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
			// c.SetCookie("Alert-msg", "alert", 3600, "", "", false, false)
			return
		}
		BlockConfig.DataAccess = c.GetInt("dataaccess")
		BlockConfig.UserId = c.GetInt("userid")
		var filter blocks.Filter

		var finalblocklist []blocks.TblBlock

		blocklist, _, err := BlockConfig.BlockList(0, 0, blocks.Filter(filter), TenantId)

		if err != nil {
			fmt.Println("collection list", err)
		}

		for _, val := range blocklist {
			var first = val.FirstName
			var last = val.LastName
			var firstn = strings.ToUpper(first[:1])
			var lastn string
			if val.LastName != "" {
				lastn = strings.ToUpper(last[:1])
			}

			val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

			var Name = firstn + lastn
			val.NameString = Name

			tagname := strings.Split(val.TagValue, ",")

			val.TagValueArr = append(val.TagValueArr, tagname...)
			img := val.CoverImage
			imgcontain := "/image-resize?name="
			flag := strings.Contains(img, imgcontain)
			if !flag {
				val.CoverImage = "/image-resize?name=" + val.CoverImage
			}
			if val.ProfileImagePath != "" {
				userimg := val.ProfileImagePath
				imgflag := strings.Contains(userimg, imgcontain)
				if !imgflag {
					val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
				}
			}

			finalblocklist = append(finalblocklist, val)
		}

		data := map[string]interface{}{"data": finalblocklist}

		bytedata, _ := json.Marshal(data)
		c.JSON(200, gin.H{"blocks": string(bytedata)})

	}
}
func DataSettinng(c *gin.Context) {
	fmt.Println("hello data setting ")
	fmt.Println("hello template setting ")
	// =====================================
	tempid := c.Param("template")
	var (
		limt   int
		offset int
		filter menu.Filter
	)

	limit := c.Query("limit")

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	pageno, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	filter.Keyword = strings.Trim(c.DefaultQuery("keyword", ""), " ")
	filter.Status = strings.Trim(c.DefaultQuery("status", ""), " ")
	filter.ToDate = strings.Trim(c.DefaultQuery("lastupdated", ""), " ")
	var filterflag bool
	if filter.Keyword != "" {
		filterflag = true
	} else {
		filterflag = false
	}

	if limit == "" {
		limt = Limit
	} else {
		limt, _ = strconv.Atoi(limit)
	}

	if pageno != 0 {
		offset = (pageno - 1) * limt
	}
	fmt.Println("filterflagfilterflagfilterflag:", filterflag)
	// ====================================

	webid, _ := strconv.Atoi(c.Query("templateid"))

	settingsdetail, err := MenuConfig.SettingsDetail(TenantId, webid)
	if err != nil {
		fmt.Println(err)
	}
	webbanner, _ := c.Cookie("webbanner")

	if webbanner == "" {

		webbanner = "true"
	}

	permisison, perr := NewAuth.IsGranted("Menu", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	var pages bool

	if webid != 0 {
		pages = true

	}
	// Websitedet, _ := MenuConfig.GetWebsiteById(webid, TenantId)
	tempidInt, _ := strconv.Atoi(tempid)
	templatedetail, err := MenuConfig.GetTemplateById(tempidInt, TenantId)

	if err != nil {

		fmt.Println(err)
	}
	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	channelslist, _, _ := ChannelConfig.ListChannel(chn.Channels{Limit: Limit, Offset: 0, Keyword: "", IsActive: false, TenantId: TenantId})

	goTemplateList, err := ReadYamlFile("websites/themes")
	if err != nil {
		fmt.Println("Failed to read YAML files:", err)

	}

	HtmlTemplate := strings.Split(goTemplateList[0].HtmlTemplates, ",")

	websitelist, _, err := MenuConfig.WebsiteList(limt, offset, menu.Filter{Keyword: filter.Keyword}, TenantId)

	baseurl := os.Getenv("BASE_URL")
	baseurl = strings.TrimPrefix(baseurl, "https://")
	baseurl = strings.TrimPrefix(baseurl, "http://")
	baseurl = strings.TrimSuffix(baseurl, "/")
	host := c.Request.Host
	isLocal := false
	var data menu.TblWebsite

	var FinalwebsiteList []menu.TblWebsite

	for _, val := range websitelist {
		val.CreatedDate = val.CreatedOn.In(TZONE).Format(Datelayout)
		if !val.ModifiedOn.IsZero() {
			val.DateString = val.ModifiedOn.In(TZONE).Format(Datelayout)
		} else {
			val.DateString = val.CreatedOn.In(TZONE).Format(Datelayout)
		}
		if strings.Contains(host, "localhost") {
			val.Subdomain = "http://" + val.Name + "." + baseurl
		} else {
			val.Subdomain = "https://" + val.Name + "." + baseurl
		}
		FinalwebsiteList = append(FinalwebsiteList, val)
		data = val
	}

	tabActive := "data"
	// c.HTML(200, "browsethemedata.html", gin.H{"csrf": csrf.GetToken(c), "baseurl": baseurl, "gotemplatepageheader": pages, "templateInfo": templatedetail, "Menu": NewMenuController(c), "linktitle": "Data", "translate": translate, "title": ModuleName, "HtmlTemplate": HtmlTemplate, "channelslist": channelslist, "TemplateTypeJSON": string(settingsdetail.TemplateType), "sociallink": string(settingsdetail.SocialMediaLink), "headerthame": settingsdetail.HeaderThame, "settingsdetail": settingsdetail, "webbanner": webbanner, "tabactive": tabActive, "web": FinalwebsiteList, "data": data, "isLocal": isLocal})
	websiteId, _ := strconv.Atoi(os.Getenv("WEBSITE_DATA_ID"))
	websiteInfo, _ := MenuConfig.GetWebsiteById(websiteId, TenantId)
	websiteInfo.CreatedDate = websiteInfo.CreatedOn.In(TZONE).Format(Datelayout)
	websiteInfo.DateString = websiteInfo.ModifiedOn.In(TZONE).Format(Datelayout)

	websiteInfo.TemplateName = templatedetail.TemplateName

	UserDetails, _, _ := NewTeam.GetUserById(websiteInfo.CreatedBy, []int{})

	c.HTML(200, "browsethemedata.html", gin.H{
		"hideConfigBtn":        true,
		"csrf":                 csrf.GetToken(c),
		"baseurl":              baseurl,
		"gotemplatepageheader": pages,
		"templatedetail":       templatedetail, // for commonheader image/desc
		"templateInfo":         templatedetail, // for tab links ({{.templateInfo.Id}})
		"web":                  websiteInfo,    // single object for commonheader fields
		"data":                 data,           // for {{.data.CreatedDate}} etc
		"UserDetails":          UserDetails,    // for {{.UserDetails.Username}}
		"Menu":                 NewMenuController(c),
		"linktitle":            "Data",
		"translate":            translate,
		"title":                ModuleName,
		"HtmlTemplate":         HtmlTemplate,
		"channelslist":         channelslist,
		"TemplateTypeJSON":     string(settingsdetail.TemplateType),
		"sociallink":           string(settingsdetail.SocialMediaLink),
		"headerthame":          settingsdetail.HeaderThame,
		"settingsdetail":       settingsdetail,
		"webbanner":            webbanner,
		"tabactive":            tabActive,
		"isLocal":              isLocal,
		"websitelist":          FinalwebsiteList,
	})
}

func MovePage(c *gin.Context) {

	var req struct {
		PageId   int    `json:"page_id"`
		TargetId int    `json:"target_id"`
		Type     string `json:"type"`
		GroupId  int    `json:"group_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	type TblTemplatePages struct {
		Id              int           `gorm:"primaryKey;auto_increment;type:serial"`
		Name            string        `gorm:"type:character varying"`
		Slug            string        `gorm:"type:character varying"`
		PageDescription string        `gorm:"type:character varying"`
		TenantId        string        `gorm:"type:character varying"`
		IsDeleted       int           `gorm:"type:integer"`
		DeletedOn       time.Time     `gorm:"type:timestamp without time zone;DEFAULT:NULL"`
		DeletedBy       int           `gorm:"DEFAULT:NULL"`
		CreatedOn       time.Time     `gorm:"type:timestamp without time zone"`
		CreatedBy       int           `gorm:"DEFAULT:NULL"`
		ModifiedOn      time.Time     `gorm:"type:timestamp without time zone;DEFAULT:NULL"`
		ModifiedBy      int           `gorm:"DEFAULT:NULL"`
		CreatedDate     string        `gorm:"-:migration;<-:false"`
		ModifiedDate    string        `gorm:"-:migration;<-:false"`
		Status          int           `gorm:"type:integer"`
		MetaTitle       string        `gorm:"type:character varying"`
		MetaDescription string        `gorm:"type:character varying"`
		MetaKeywords    string        `gorm:"type:character varying"`
		MetaSlug        string        `gorm:"type:character varying"`
		OgImage         string        `gorm:"type:character varying"`
		WebsiteId       int           `gorm:"type:integer"`
		MenuNames       string        `gorm:"-"`
		PageType        string        `gorm:"type:character varying"`
		CustomPagePath  string        `gorm:"type:character varying"`
		ParentId        int           `gorm:"type:integer"`
		OrderIndex      int           `gorm:"type:integer"`
		HtmlDescription template.HTML `gorm:"-"`
		CloneCount      int           `gorm:"type:integer"`
		StructureId     int           `gorm:"type:integer"`
		GroupId         int           `gorm:"type:integer"`
	}
	var page menu.TblTemplatePages
	if err := db.First(&page, req.PageId).Error; err != nil {
		c.JSON(404, gin.H{"error": "page not found"})
		return
	}

	var newParentId, newGroupId, newOrder int

	if req.Type == "group" && req.GroupId > 0 {

		newGroupId = req.GroupId
		newParentId = 0
		db.Model(&menu.TblTemplatePages{}).
			Where("group_id=? and is_deleted=0", req.GroupId).
			Select("COALESCE(max(order_index),0)").Scan(&newOrder)
		newOrder++

	} else if req.Type == "page" && req.TargetId > 0 {

		newParentId = req.TargetId
		newGroupId = 0
		db.Model(&menu.TblTemplatePages{}).
			Where("parent_id=? and is_deleted=0", req.TargetId).
			Select("COALESCE(max(order_index),0)").Scan(&newOrder)
		newOrder++

	} else if req.Type == "direct" && req.TargetId > 0 {

		newParentId = 0
		newGroupId = 0
		db.Model(&menu.TblTemplatePages{}).
			Where("parent_id=0 and group_id=0 and structure_id=? and is_deleted=0", page.StructureId).
			Select("COALESCE(max(order_index),0)").Scan(&newOrder)
		newOrder++

	} else if req.TargetId == 0 && req.GroupId == 0 {

		newParentId = 0
		newGroupId = 0
		db.Model(&menu.TblTemplatePages{}).
			Where("parent_id=0 and group_id=0 and structure_id=? and is_deleted=0", page.StructureId).
			Select("COALESCE(max(order_index),0)").Scan(&newOrder)
		newOrder++

	} else {

		newParentId = page.ParentId
		newGroupId = page.GroupId
		db.Model(&menu.TblTemplatePages{}).
			Where("parent_id=? and group_id=? and structure_id=? and is_deleted=0", newParentId, newGroupId, page.StructureId).
			Select("COALESCE(max(order_index),0)").Scan(&newOrder)
		newOrder++
	}

	// Slug uniqueness check - same slug is only allowed at a different level.
	// Direct pages share the root (parent_id=0, group_id=0), child pages share
	// their parent (parent_id, group_id=0) and group pages share the group
	// (parent_id=0, group_id).
	var count int64
	DB.Table("tbl_template_pages").
		Where(
			"slug = ? AND parent_id = ? AND group_id = ? AND tenant_id = ? AND is_deleted = 0 AND id != ?",
			page.Slug,
			newParentId,
			newGroupId,
			TenantId,
			req.PageId,
		).
		Count(&count)

	if count > 0 {
		c.JSON(400, gin.H{
			"error": "A page with the same slug already exists at this location",
		})
		return
	}

	db.Model(&menu.TblTemplatePages{}).Where("id=?", req.PageId).Updates(map[string]interface{}{
		"parent_id":   newParentId,
		"group_id":    newGroupId,
		"order_index": newOrder,
		// "modified_by":userid,
		"modified_on": time.Now(),
	})

	c.JSON(200, gin.H{"message": "page moved"})
}

func GenerateSlug(text string) string {

	// convert to lowercase and trim spaces
	text = strings.ToLower(strings.TrimSpace(text))

	// remove special characters except word, space, hyphen
	reg := regexp.MustCompile(`[^\w\s-]`)
	text = reg.ReplaceAllString(text, "")

	// replace spaces with -
	reg = regexp.MustCompile(`\s+`)
	text = reg.ReplaceAllString(text, "-")

	// replace multiple - with single -
	reg = regexp.MustCompile(`-+`)
	text = reg.ReplaceAllString(text, "-")

	// remove starting and ending -
	text = strings.Trim(text, "-")

	return text
}

// page controllers

// save page

func SavePageStructure(c *gin.Context) {

	fmt.Println("SavePageStructureSavePageStructure")
	structurename := c.PostForm("structturename")
	structuredesc := c.PostForm("Structuredesc")
	landingPageSlug := c.PostForm("landing_page_slug")
	metatitle := c.PostForm("metatitle")
	metadescription := c.PostForm("metadescription")
	metakeywords := c.PostForm("metakeywords")

	fmt.Println("tenant_id", TenantId)

	now := time.Now().UTC()

	slug := GenerateSlug(structurename)

	structure := menu.TblStructures{
		StructureName:        structurename,
		StructureSlug:        slug,
		StructureDescription: structuredesc,
		LandingPageSlug: landingPageSlug,
		TenantId:             TenantId,
		CreatedOn:            now,
		CreatedBy:            TenantId,
		MetaTitle: metatitle,
		MetaKeywords: metakeywords,
		MetaDescription: metadescription,
		IsDeleted:            0,
	}

	strctures, err := MenuConfig.Addstructuredata(structure)

	userid := c.GetInt("userid")

	var routeinput chn.TblRouteSlugs
	routeinput.ProductId = strctures.Id
	routeinput.Slug = strctures.StructureSlug
	routeinput.TenantId = TenantId
	routeinput.ModuleName = "Pagestructure"
	routeinput.CreatedBy = userid
	_, err1 := ChannelConfig.CreateGenetricRouteslug(routeinput)

	if err1 != nil {
		fmt.Println("CreateGenetricpagestructureRouteslug", err1)
	}

	if err != nil {
		c.JSON(400, gin.H{"status": 0, "Message": "Structure data not created"})
		return
	}

	c.Redirect(302, "/admin/website/pages/")

}

// func GetStructureData(tenant_id string) (StructureListResponse []StructureListResponse, err error) {

// 	// Tenantid := TenantId // get from session/JWT

// 	structures, err := MenuConfig.GetStructureDataBasedOnTenant(tenant_id)

// 	if err != nil {

// 		return nil, err
// 	}

// 	return structures, nil

// }

func CreatePageGroup(c *gin.Context) {
	groupname := c.PostForm("groupname")
	groupslug := c.PostForm("groupslug")
	structure_id := c.PostForm("structureid")

	fmt.Println("groupname:", c.PostForm("groupname"))
	fmt.Println("groupslug:", c.PostForm("groupslug"))
	fmt.Println("structure_id:", c.PostForm("structureid"))

	structureid, _ := strconv.Atoi(structure_id)

	fmt.Println("tenant_id", TenantId)

	var existingGroup menu.TblPageGroup
	if err := DB.Table("tbl_page_groups").Where("group_slug = ? AND structure_id = ? AND tenant_id = ? AND is_deleted = 0", groupslug, structureid, TenantId).First(&existingGroup).Error; err == nil {
		c.JSON(409, gin.H{"status": 0, "Message": "Group slug already exists"})
		return
	}

	now := time.Now().UTC()

	group := menu.TblPageGroup{
		GroupName:   groupname,
		GroupSlug:   groupslug,
		TenantId:    TenantId,
		CreatedOn:   now,
		CreatedBy:   TenantId,
		StructureId: structureid,
		IsDeleted:   0,
	}

	err := MenuConfig.Addpagegroupdata(&group)

	StructureDetails, _ := MenuConfig.GetStructureDetailsBasedonId(structureid)

	if err != nil {
		c.JSON(400, gin.H{"status": 0, "Message": "Page Group data not created"})
		return
	}

	c.Redirect(302, "/admin/website/pages/"+StructureDetails.StructureSlug)
}

func PageDetails(c *gin.Context) {

	Pagestructureslug := c.Param("structure")
	Pagepath := c.Param("path")

	if strings.HasPrefix(Pagepath, "/images/") ||
		strings.HasPrefix(Pagepath, "/css/") ||
		strings.HasPrefix(Pagepath, "/js/") ||
		strings.HasSuffix(Pagepath, ".png") ||
		strings.HasSuffix(Pagepath, ".jpg") ||
		strings.HasSuffix(Pagepath, ".css") ||
		strings.HasSuffix(Pagepath, ".js") ||
		strings.HasSuffix(Pagepath, ".ico") {
		c.Status(http.StatusNotFound)
		return
	}

	var pageSlug string
	// var groupSlug string
	parts := strings.Split(
		strings.Trim(Pagepath, "/"),
		"/",
	)
	pageidd, err := strconv.Atoi(parts[len(parts)-1])
	fmt.Println("PageidPageid", Pagestructureslug, "Pagepath", Pagepath, "pageidd", pageidd)

	if len(parts) == 1 {

		// direct page

		pageSlug = parts[0]

	}

	if len(parts) == 2 {

		// group page

		// groupSlug = parts[0]
		pageSlug = parts[1]

	}

	fmt.Println("pageeeeslug", pageSlug)

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("menu authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("Menu authorization error")
		c.Redirect(301, "/403-page")
		return
	}
	var editpage bool
	var mode string
	// pageid, _ := strconv.Atoi(c.Param("id"))

	// webid, _ := strconv.Atoi(c.Query("webid"))

	PageDetail, _ := MenuConfig.GetPageBySlugbyId(pageidd, TenantId)

	fmt.Println("PageDetailPageDetail", PageDetail.PageType)

	if PageDetail.PageDescription != "" {

		editpage = true

		mode = "edit"
	} else {

		mode = "create"
	}

	Websitedet, _ := MenuConfig.GetWebsiteById(0, TenantId)

	templatedetail, err := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	if err != nil {

		fmt.Println(err)
	}

	channelist, clerr := ChannelConfig.GetPermissionChannel(TenantId)
	if clerr != nil {
		ErrorLog.Printf("create Entry listchannel error: %s", clerr)
	}

	templatedetail.DateString = templatedetail.CreatedOn.In(TZONE).Format(Datelayout)

	var bytedata1 []byte

	var bytedata2 []byte

	var finalblocklist []blocks.TblBlock

	blocklist, _, err := BlockConfig.BlockList(0, 0, blocks.Filter{}, TenantId)

	if err != nil {
		fmt.Println("collection list", err)
	}

	for _, val := range blocklist {
		var first = val.FirstName
		var last = val.LastName
		var firstn = strings.ToUpper(first[:1])
		var lastn string
		if val.LastName != "" {
			lastn = strings.ToUpper(last[:1])
		}

		val.ChannelNames = strings.Split(val.ChannelSlugname, ",")

		var Name = firstn + lastn
		val.NameString = Name

		tagname := strings.Split(val.TagValue, ",")

		val.TagValueArr = append(val.TagValueArr, tagname...)
		img := val.CoverImage
		imgcontain := "/image-resize?name="
		flag := strings.Contains(img, imgcontain)
		if !flag {
			val.CoverImage = "/image-resize?name=" + val.CoverImage
		}
		if val.ProfileImagePath != "" {
			userimg := val.ProfileImagePath
			imgflag := strings.Contains(userimg, imgcontain)
			if !imgflag {
				val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
			}
		}

		finalblocklist = append(finalblocklist, val)

	}

	data := map[string]interface{}{"data": finalblocklist}

	bytedata1, _ = json.Marshal(data)

	if permisison {

		endurl := os.Getenv("MASTER_BLOCKS_ENDPOINTURL")
		req, err := http.NewRequest("GET", endurl, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request: " + err.Error()})
			return
		}

		query := req.URL.Query()

		req.URL.RawQuery = query.Encode()
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		masterconnect := true

		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Println("Error connecting to master server:", err)
			masterconnect = false
		} else {
			defer resp.Body.Close()
		}

		var responseData ResponseData
		if masterconnect {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err == nil {
				fmt.Println("Error response:", err)
				resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				err = json.NewDecoder(resp.Body).Decode(&responseData)
				if err != nil {
					masterconnect = false
				}
			} else {
				masterconnect = false
			}
		}

		if !masterconnect {
			responseData = ResponseData{
				DefaultList:    []models.TblMstrBlocks{},
				AllList:        []models.TblMstrBlocks{},
				FinalblockList: []models.TblMstrBlocks{},
				BlockCount:     0,
			}
		}

		permisison, perr := NewAuth.IsGranted("Blocks", auth.CRUD, TenantId)
		if perr != nil {
			ErrorLog.Printf("block collection list authorization error: %s", perr)
			c.Redirect(301, "/403-page")
			return
		}
		if !permisison {

			ErrorLog.Printf("Block authorization error: %s", perr)
			c.Redirect(301, "/403-page")
			return
		}

		blockBannerValue, _ := c.Cookie("blockbanner")
		if blockBannerValue == "" {
			blockBannerValue = "true"
		}

		// fmt.Println(responseData.FinalblockList,"checkdata")
		data := map[string]interface{}{"data": responseData.FinalblockList}

		bytedata2, _ = json.Marshal(data)
	}
	selectedtype, _ := GetSelectedType()

	Formlist, _, _, err := FormConfig.FormBuildersList(100, 0, forms.Filter{}, TenantId, 3, 0, "", 0)
	publicFORMList := map[string]interface{}{"data": Formlist}
	publicFORMListbyte, _ := json.Marshal(publicFORMList)

	baseurl := os.Getenv("BASE_URL")

	urlpath := map[string]interface{}{"path": baseurl + "uploadb64image", "payload": "imagedata", "success": map[string]interface{}{"imagepath": "imagepath", "imagename": "imagename"}}

	newpath := os.Getenv("BASE_URL")

	ubyte, _ := json.Marshal(urlpath)

	templatepagelist, _, err := MenuConfig.GetTemplatePageList(100, 0, menu.Filter{}, TenantId, 0)

	ModuleName, _, _ := ModuleRouteName(c)

	translate, _ := TranslateHandler(c)

	allTemplateInfos, _ := ReadYamlFile("websites/themes")
	WEBSITE_DATA_ID := os.Getenv("WEBSITE_DATA_ID")
	websiteId, _ := strconv.Atoi(WEBSITE_DATA_ID)
	website, _ := MenuConfig.GetWebsiteById(websiteId, TenantId)
	Template, err := MenuConfig.GetTemplateById(website.TemplateId, TenantId)

	// id, _ := strconv.Atoi(Pageid)

	structuredetails, err := MenuConfig.GetStructureDetails(Pagestructureslug, TenantId)

	if err != nil {

		fmt.Println("PagestructureDeatails err")
	}

	// Websitedett, _ := MenuConfig.GetWebsiteById(0, TenantId)

	// templatedetail, _ := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)
	fmt.Println("pageeedetails", structuredetails)

	PageDetail.CreatedDate = PageDetail.CreatedOn.In(TZONE).Format(Datelayout)

	// Build breadcrumb parent chain: walk up ParentId to root
	type BreadcrumbItem struct {
		Id        int    `json:"Id"`
		Name      string `json:"Name"`
		PageType  string `json:"PageType"`
		GroupName string `json:"GroupName"`
	}
	var breadcrumbPath []BreadcrumbItem
	if PageDetail.Id != 0 {
		breadcrumbPath = append(breadcrumbPath, BreadcrumbItem{Id: PageDetail.Id, Name: PageDetail.Name, PageType: PageDetail.PageType})
		currentParentId := PageDetail.ParentId
		for i := 0; i < 10 && currentParentId > 0; i++ {
			parentPage, perr := MenuConfig.GetPageById(currentParentId, TenantId)
			if perr != nil || parentPage.Id == 0 {
				break
			}
			breadcrumbPath = append([]BreadcrumbItem{{Id: parentPage.Id, Name: parentPage.Name, PageType: parentPage.PageType}}, breadcrumbPath...)
			currentParentId = parentPage.ParentId
		}
		// Find group name from root ancestor's GroupId
		if len(breadcrumbPath) > 0 {
			rootPage := breadcrumbPath[0]
			if rootPage.Id != 0 {
				rootDetail, rerr := MenuConfig.GetPageById(rootPage.Id, TenantId)
				if rerr == nil && rootDetail.GroupId > 0 {
					for _, grp := range structuredetails.PageGroups {
						if grp.Id == rootDetail.GroupId {
							for i := range breadcrumbPath {
								breadcrumbPath[i].GroupName = grp.GroupName
							}
							break
						}
					}
				}
			}
		}
	}
	breadcrumbPathJSON, _ := json.Marshal(breadcrumbPath)

	custompagelist, _ := getCustomPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))
	// BlockURL := os.Getenv("S3_ENDPOINT_URL")
	landingpagelist, _ := GetLandingPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))
	BlockURL := os.Getenv("S3_ENDPOINT_URL")
	pageTreeJSON, _ := json.Marshal(structuredetails.Pages)
	pageGroupsJSON, _ := json.Marshal(structuredetails.PageGroups)
	c.HTML(200, "pagestructuredetails.html", gin.H{"csrf": csrf.GetToken(c), "templatedetail": templatedetail, "structuredetails": structuredetails, "custompagelist": custompagelist, "landingpagelist": landingpagelist, "structureid": structuredetails.TblStructures.Id, "channellist": channelist, "websitedetail": Websitedet, "pagelist": templatepagelist, "PageDetail": PageDetail, "editpage": editpage, "Storagepath": string(ubyte), "uploadurl": newpath, "StorageType": selectedtype.SelectedType, "blocks": string(bytedata1), "defaultblocks": string(bytedata2), "Mode": mode, "Menu": NewMenuController(c), "linktitle": "Website", "translate": translate, "title": ModuleName, "publicdata": string(publicFORMListbyte), "BlockURL": BlockURL, "BASE_URL": baseurl, "templatelist": allTemplateInfos, "TemplateName": Template.TemplateName, "pageTreeJSON": string(pageTreeJSON), "pageGroupsJSON": string(pageGroupsJSON), "breadcrumbPathJSON": string(breadcrumbPathJSON)})
}

func PagestructureDetails(c *gin.Context) {

	Pageslug := c.Param("structure")

	structuredetails, _ := MenuConfig.GetStructureDetails(Pageslug, TenantId)

	Websitedet, _ := MenuConfig.GetWebsiteById(0, TenantId)

	templatedetail, _ := MenuConfig.GetTemplateById(Websitedet.TemplateId, TenantId)

	custompagelist, _ := getCustomPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))

	landingpagelist, _ := GetLandingPagesList(strings.ToLower(strings.ReplaceAll(templatedetail.TemplateName, " ", "_")))
	BlockURL := os.Getenv("S3_ENDPOINT_URL")

	BASE_URL := os.Getenv("BASE_URL")

	channelist, _ := ChannelConfig.GetPermissionChannel(TenantId)

	translate, _ := TranslateHandler(c)

	allTemplateInfos, _ := ReadYamlFile("websites/themes")

	ModuleName, _, _ := ModuleRouteName(c)

	var bytedata1 []byte
	var bytedata2 []byte
	var mode string

	finalblocklist := []blocks.TblBlock{}
	blocklist, _, _ := BlockConfig.BlockList(0, 0, blocks.Filter{}, TenantId)
	for _, val := range blocklist {
		var first = val.FirstName
		var last = val.LastName
		var firstn = strings.ToUpper(first[:1])
		var lastn string
		if val.LastName != "" {
			lastn = strings.ToUpper(last[:1])
		}
		val.ChannelNames = strings.Split(val.ChannelSlugname, ",")
		var Name = firstn + lastn
		val.NameString = Name
		tagname := strings.Split(val.TagValue, ",")
		val.TagValueArr = append(val.TagValueArr, tagname...)
		img := val.CoverImage
		imgcontain := "/image-resize?name="
		flag := strings.Contains(img, imgcontain)
		if !flag {
			val.CoverImage = "/image-resize?name=" + val.CoverImage
		}
		if val.ProfileImagePath != "" {
			userimg := val.ProfileImagePath
			imgflag := strings.Contains(userimg, imgcontain)
			if !imgflag {
				val.ProfileImagePath = "/image-resize?name=" + val.ProfileImagePath
			}
		}
		finalblocklist = append(finalblocklist, val)
	}
	data := map[string]interface{}{"data": finalblocklist}
	bytedata1, _ = json.Marshal(data)
	bytedata2, _ = json.Marshal(data)

	Formlist, _, _, _ := FormConfig.FormBuildersList(100, 0, forms.Filter{}, TenantId, 3, 0, "", 0)
	publicFORMList := map[string]interface{}{"data": Formlist}
	publicFORMListbyte, _ := json.Marshal(publicFORMList)

	urlpath := map[string]interface{}{"path": BASE_URL + "uploadb64image", "payload": "imagedata", "success": map[string]interface{}{"imagepath": "imagepath", "imagename": "imagename"}}
	ubyte, _ := json.Marshal(urlpath)

	selectedtype, _ := GetSelectedType()

	PageDetail := menu.TblTemplatePages{}

	fmt.Println("structuredetailsstructuredetailsss", structuredetails.FirstPage)

	if structuredetails.FirstPage.Id != 0 {

		c.Redirect(
			http.StatusFound,
			fmt.Sprintf(
				"/admin/website/pages/%s/%s/%d",
				structuredetails.TblStructures.StructureSlug,
				structuredetails.FirstPage.Slug,
				structuredetails.FirstPage.Id,
			),
		)
		return
	}

	pageTreeJSON, _ := json.Marshal(structuredetails.Pages)
	pageGroupsJSON, _ := json.Marshal(structuredetails.PageGroups)
	breadcrumbPathJSON, _ := json.Marshal([]struct{}{})

	c.HTML(200, "pagestructuredetails.html", gin.H{
		"csrf":               csrf.GetToken(c),
		"templatedetail":     templatedetail,
		"structuredetails":   structuredetails,
		"custompagelist":     custompagelist,
		"landingpagelist":    landingpagelist,
		"structureid":        structuredetails.TblStructures.Id,
		"BlockURL":           BlockURL,
		"BASE_URL":           BASE_URL,
		"channellist":        channelist,
		"translate":          translate,
		"templatelist":       allTemplateInfos,
		"title":              ModuleName,
		"blocks":             string(bytedata1),
		"defaultblocks":      string(bytedata2),
		"publicdata":         string(publicFORMListbyte),
		"Mode":               mode,
		"Storagepath":        string(ubyte),
		"uploadurl":          BASE_URL,
		"StorageType":        selectedtype.SelectedType,
		"Menu":               NewMenuController(c),
		"linktitle":          "Website",
		"websitedetail":      Websitedet,
		"PageDetail":         PageDetail,
		"editpage":           false,
		"pageTreeJSON":       string(pageTreeJSON),
		"pageGroupsJSON":     string(pageGroupsJSON),
		"breadcrumbPathJSON": string(breadcrumbPathJSON),
	})

}

func EditStructure(c *gin.Context) {

	structureID, _ := strconv.Atoi(c.PostForm("structureid"))
	structureName := c.PostForm("structturename")
	structureDesc := c.PostForm("Structuredesc")
	landingPageSlug := c.PostForm("landing_page_slug")
	metatitle := c.PostForm("metatitle")
	metadescription := c.PostForm("metadescription")
	metakeywords := c.PostForm("metakeywords")
	fmt.Println("metatitless",metatitle,"metadescription",metadescription,"metakeywords",metakeywords)

	slug := GenerateSlug(structureName)

	err := MenuConfig.EditStructure(
    structureID,
    structureName,
    structureDesc,
    TenantId,
    metatitle,
    metadescription,
    metakeywords,
    slug,
)
	if err != nil {
		c.JSON(400, gin.H{
			"status":  0,
			"Message": "Structure data not updated",
		})
		return
	}
	SetStructureLandingPageSlug(structureID, landingPageSlug, TenantId)

	c.Redirect(302, "/admin/website/pages/")
}
func DeleteStructure(c *gin.Context) {

	structureID, _ := strconv.Atoi(c.Param("id"))

	err := MenuConfig.DeleteStructure(structureID, TenantId)
	if err != nil {
		ErrorLog.Printf("delete structure error: %s", err)
		c.Redirect(301, "/403-page")
		return
	}

	c.Redirect(302, "/admin/website/pages/")
}

func EditPageGroup(c *gin.Context) {

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	id, _ := strconv.Atoi(c.PostForm("id"))
	groupName := c.PostForm("groupname")
	groupSlug := c.PostForm("groupslug")
	structureID, _ := strconv.Atoi(c.PostForm("structureid"))

	err := MenuConfig.EditPageGroup(id, groupName, groupSlug, structureID, TenantId)
	if err != nil {
		ErrorLog.Printf("edit page group error: %s", err)
		c.SetCookie("Alert-msg", err.Error(), 3600, "", "", false, false)
		c.Redirect(301, "/admin/website/pages/")
		return
	}

	structureDetails, _ := MenuConfig.GetStructureDetailsBasedonId(structureID)
	url := "/admin/website/pages/" + structureDetails.StructureSlug

	c.SetCookie("get-toast", "Page Group Updated Successfully", 3600, "", "", false, false)
	c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
	c.Redirect(302, url)
}

func DeletePagegroup(c *gin.Context) {

	permisison, perr := NewAuth.IsGranted("Website", auth.CRUD, TenantId)
	if perr != nil {
		ErrorLog.Printf("website authorization error: %s", perr)
	}

	if !permisison {
		ErrorLog.Printf("website authorization error")
		c.Redirect(301, "/403-page")
		return
	}

	pageGroupID, _ := strconv.Atoi(c.Query("id"))
	structureID, _ := strconv.Atoi(c.Query("structureid"))

	structureDetails, _ := MenuConfig.GetStructureDetailsBasedonId(structureID)
	url := "/admin/website/pages/" + structureDetails.StructureSlug

	err := MenuConfig.DeletePageGroup(pageGroupID, TenantId)
	if err != nil {
		ErrorLog.Printf("delete page group error: %s", err)
		c.SetCookie("Alert-msg", ErrInternalServerError, 3600, "", "", false, false)
		c.Redirect(301, url)
		return
	}

	c.SetCookie("get-toast", "Page Group Deleted Successfully", 3600, "", "", false, false)
	c.SetCookie("Alert-msg", "success", 3600, "", "", false, false)
	c.Redirect(301, url)
}

func CheckPageGroupDuplicateSlug(c *gin.Context) {

	groupSlug := c.PostForm("group_slug")
	structureID, _ := strconv.Atoi(c.PostForm("structure_id"))
	groupID, _ := strconv.Atoi(c.PostForm("group_id"))

	exists, err := MenuConfig.CheckPageGroupDuplicateSlug(groupSlug, structureID, groupID, TenantId)
	if err != nil {
		json.NewEncoder(c.Writer).Encode(false)
		return
	}

	json.NewEncoder(c.Writer).Encode(exists)
}

func DuplicateslugBasedOnGroupStructure(c *gin.Context) {

	groupID, _ := strconv.Atoi(c.PostForm("group_id"))
	structureID, _ := strconv.Atoi(c.PostForm("structureid"))
	slug := c.PostForm("slug_name")

	duplicate, err := MenuConfig.DuplicateSlugBasedOnGroupStructure(slug, groupID, structureID)
	if err != nil {
		json.NewEncoder(c.Writer).Encode(false)
		return
	}

	json.NewEncoder(c.Writer).Encode(duplicate)
}



