document.addEventListener("DOMContentLoaded", function () {

    // Build breadcrumbs on page load
    (function buildBreadcrumb() {
        var structureName = document.getElementById("structureName");
        var currentPageIdEl = document.getElementById("currentPageId");
        var currentPageParentIdEl = document.getElementById("currentPageParentId");
        var currentPageGroupIdEl = document.getElementById("currentPageGroupId");
        var breadcrumbEl = document.getElementById("pageBreadcrumb");
        var hierarchyEl = document.getElementById("pageHierarchy");
        if (!structureName || !currentPageIdEl) return;

        var currentPageId = parseInt(currentPageIdEl.value) || 0;
        var currentPageParentId = parseInt(currentPageParentIdEl.value) || 0;
        var currentPageGroupId = parseInt(currentPageGroupIdEl.value) || 0;

        var pageTreeEl = document.getElementById("pageTreeData");
        var pageGroupsEl = document.getElementById("pageGroupsData");
        var breadcrumbPathEl = document.getElementById("breadcrumbPathData");
        var pageTree = pageTreeEl ? JSON.parse(pageTreeEl.value) : [];
        var pageGroups = pageGroupsEl ? JSON.parse(pageGroupsEl.value) : [];
        var breadcrumbPath = breadcrumbPathEl ? JSON.parse(breadcrumbPathEl.value) : [];

        // Set structure name in top breadcrumb
        var structureEl = document.getElementById("breadcrumbStructure");
        if (structureEl) structureEl.textContent = structureName.value;

        // === 1. Top breadcrumb: Home > Page > Structure > [Group] ===
        // Determine group name from breadcrumbPath (root ancestor's GroupName)
        var groupName = "";
        if (breadcrumbPath.length > 0 && breadcrumbPath[0].GroupName) {
            groupName = breadcrumbPath[0].GroupName;
        }
        if (groupName) {
            var grpSep = document.createElement("span");
            grpSep.innerHTML = '<img src="/public/img/caret-right.svg" alt="">';
            breadcrumbEl.appendChild(grpSep);
            var grpLink = document.createElement("a");
            grpLink.className = "text-xs text-[#757575] font-light hover:text-[#202124] hover:underline line-clamp-1";
            grpLink.href = "javascript:void(0)";
            grpLink.textContent = groupName;
            breadcrumbEl.appendChild(grpLink);
        }

        // === 2. Page hierarchy: Parent > Child > SubChild ===
        // Use server-built breadcrumbPath (walks ParentId chain) for all cases
        if (breadcrumbPath.length > 0 && hierarchyEl) {
            for (var p = 0; p < breadcrumbPath.length; p++) {
                var page = breadcrumbPath[p];
                if (p > 0) {
                    var sep = document.createElement("img");
                    sep.src = "/public/img/home-sub-icon.svg";
                    sep.alt = "";
                    hierarchyEl.appendChild(sep);
                }

                if (p === breadcrumbPath.length - 1) {
                    var lastSpan = document.createElement("span");
                    lastSpan.className = "text-[14px] sm:text-[16px] leading-[20px] font-500 text-[#10A37F]";
                    lastSpan.textContent = page.Name + (page.PageType ? " (" + page.PageType + ")" : "");
                    hierarchyEl.appendChild(lastSpan);
                } else {
                    var pgLink = document.createElement("span");
                    pgLink.className = "text-[14px] sm:text-[16px] leading-[20px] font-500 text-[#202124]";
                    pgLink.textContent = page.Name;
                    hierarchyEl.appendChild(pgLink);
                }
            }
        } else if (hierarchyEl) {
            var pgName = document.createElement("span");
            pgName.className = "text-[14px] sm:text-[16px] leading-[20px] font-500 text-[#10A37F]";
            pgName.textContent = structureName.value;
            hierarchyEl.appendChild(pgName);
        }
    })();

    // Redirect logic for structure landing page
    let currentPath = window.location.pathname;


    // only redirect from structure page
    // example: /admin/website/pages/testing-3
    let pathParts = currentPath.split("/").filter(Boolean);


    if (pathParts.length !== 4) {
        return;
    }


    // direct page first
    let directPage = document.querySelector(".direct-page");


    if (directPage) {

        let target = new URL(directPage.href).pathname;


        if (currentPath !== target) {

            window.location.href = target;

        }

        return;
    }



    // group page first
    let groupPage = document.querySelector(".group-page");


    if (groupPage) {

        let target = new URL(groupPage.href).pathname;


        if (currentPath !== target) {

            window.location.href = target;

        }

        return;
    }


});

document.addEventListener("DOMContentLoaded", function () {

    let currentUrl = window.location.pathname;

    const parts = window.location.pathname.split("/").filter(Boolean);
    const currentSlug = parts[parts.length - 2];
    const structureSlug = parts[3] || "";
    var slugParts = parts.slice(4, -1);
    if (!structureSlug.startsWith("default")) {
        slugParts = parts.slice(3, -1);
    }
    const slug = slugParts.join("/");
    console.log("currentSlugcurrentSlug", currentSlug);


    $("#page-preview").attr("href", "/" + slug);


    document.querySelectorAll(".page-link").forEach(function (link) {

        let pageSlug = link.getAttribute("data-slug");


        if (pageSlug === currentSlug) {

            link.classList.add("bg-gray-100");

            link.querySelector("p").classList.add("text-black");

        }

    });

});

/*accordion*/
$(document).ready(function () {
    $('.accord-bt').click(function () {
        var parent = $(this).closest('.sk-doc-tp');
        $(this).toggleClass('active');
        parent.find('.doc-lst').toggleClass('hidden');
        parent.find('.active').removeClass('hidden');
        parent.find('.arrow').toggleClass(' rotate-180');
    });
});

/*toggle sidebar*/
$(document).ready(function () {
    $('.toggle-button').click(function () {
        $('#sk-aside ').toggleClass('max-md:-translate-x-full');
        $('main ').toggleClass('dropbck');
    });
});

/*search*/
$(document).ready(function () {
    $(".srchBtn-togg").click(function () {
        $(this).next('input').toggleClass('w-[calc(100%-36px)] h-full block ');
        $(this).next('input').toggleClass('hidden ');
        $(this).parent('div').toggleClass('w-[32px] w-[300px] justify-start p-2.5 border border-[#ECECEC] rounded-sm gap-3 overflow-hidden ');
    });
});

/*create entires right side tab open*/

$(document).ready(function () {
    $('.tab-togg').click(function () {
        $('.editor-tabs').toggleClass('translate-x-[100%]');
        $('.editor-bdy').toggleClass('mr-[387px]');

    });
});

/*create entires right side tab2 open*/
$(document).ready(function () {
    $('.tab-togg2').click(function () {
        $('.editor-tabs2').toggleClass('translate-x-[-478px] max-lg:translate-x-[0] max-lg:z-[999]  max-lg:min-w-[478px]');
        $('.editor-tabs2').toggleClass('translate-x-[100%]');
        $('.editor-tabs').toggleClass('shadow-[-2px_0px_6px_0px_#0000000D]');
        $('.editor-tabs2').toggleClass(' shadow-[-8px_0px_16px_0px_#0000000D]');



    });
    $('.tab-togg3').click(function () {
        $('.editor-tabs3').toggleClass('translate-x-[-478px] max-lg:translate-x-[0] max-lg:z-[999]  max-lg:min-w-[478px]');
        $('.editor-tabs3').toggleClass('translate-x-[100%]');
        $('.editor-tabs').toggleClass('shadow-[-2px_0px_6px_0px_#0000000D]');
        $('.editor-tabs3').toggleClass(' shadow-[-8px_0px_16px_0px_#0000000D]');

    });

});



/*Media modal*/
document.addEventListener('DOMContentLoaded', function () {
    var offcanvasElement = document.getElementById('mediaModal');
    var modalElement = new bootstrap.Modal(document.getElementById('addCategory'));
    offcanvasElement.addEventListener('show.bs.offcanvas', function () {
        modalElement.hide();
    });
});



/*create entries editor options*/

$(document).ready(function () {
    $('.hvr-bg').on('click', function () {
        var isVisible = $(this).next().hasClass('hidden');

        $('.elemt-pt').addClass('hidden').removeClass('animate-dropanime');
        $('.hvr-bg').removeClass('bg-[#EFEFEF]');

        if (isVisible) {
            $(this).toggleClass('bg-[#EFEFEF]');
            $(this).next().toggleClass('hidden animate-dropanime');
        }
    });

    $('.cls-hvr-dp').hover(function () {
        $('.elemt-pt').addClass('hidden');
        $('.elemt-pt').removeClass('animate-dropanime');
        $('.hvr-bg').removeClass('bg-[#EFEFEF]');
    });

    $('.element-list a').click(function () {
        $('.elemt-pt').addClass('hidden');
        $('.elemt-pt').removeClass('animate-dropanime');
        $('.hvr-bg').removeClass('bg-[#EFEFEF]');
    });
});

/*block hide and show*/
$(document).ready(function () {
    $('.hd-crd-btn').click(function () {
        $('#hd-crd, .hd-crd-btn').toggleClass('hide');
    });
});



document.addEventListener('DOMContentLoaded', function () {
    var tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'));
    tooltipTriggerList.forEach(function (tooltipTriggerEl) {
        new bootstrap.Tooltip(tooltipTriggerEl);
    });
});





var languagedata

/** */
$(document).ready(async function () {

    var languagepath = $('.language-group>button').attr('data-path')

    await $.getJSON(languagepath, function (data) {

        languagedata = data
    })

    $('.Content').addClass('checked');

})



$(document).on('click', '.custom-page', function () {

    $('.pagetype').val('static-page')
    $('.pagesDropdown').removeClass('hidden')
})

$(document).on('click', '#categoryclick', function () {


    customepage = $(this).attr('data-name').trim()

    $('.selectpage').val(customepage)

    $('.customchooseerr').addClass('hidden')

    $(this).closest('.dropdown').find('.pagepath').val(customepage);

    $(this).closest('.dropdown-menu').removeClass('show')


})

$(document).on('click', '.dynamicradio', function () {

    $('.pagetype').val('editor-page')

    $('.slugdiv').removeClass('hidden')

    $('.staticpagedropdown').addClass('hidden')

    $('.landingpagedropdown').addClass('hidden')



})


$(document).on('click', '.blockradio', function () {

    $('.pagetype').val('block-page')

    $('.slugdiv').addClass('hidden')

    $('.staticpagedropdown').addClass('hidden')

    $('.landingpagedropdown').addClass('hidden')



})
$(document).on('click', '.staticradio', function () {

    $('.pagetype').val('static-page')

    $('.staticpagedropdown').removeClass('hidden')

    $('.landingpagedropdown').addClass('hidden')

    $('.selectpage').val("")

    $('.customchooseerr').addClass('hidden')

    $('.customselectpage').val("")

    $('.slugdiv').removeClass('hidden')
})

$(document).on('click', '.landingradio', function () {

    $('.pagetype').val('landing-page')

    $('.staticpagedropdown').addClass('hidden')

    $('.landingpagedropdown').removeClass('hidden')

    $('.selectpage').val("")

    $('.customchooseerr').addClass('hidden')

    $('.landingselectpage').val("")

    $('.slugdiv').removeClass('hidden')

})
$(document).on('keyup', '.customepage_name', function () {

    $('.customnameerr').addClass('hidden')



})

$(document).on('keyup', '.customepage_slug', function () {

    $('.customslugerr').addClass('hidden')

})
$(document).on('keyup', '.dynamicpage_name', function () {

    $('.dynamicnameerr').addClass('hidden')

})
$(document).on('keyup', '.dynamicpage_slug', function () {

    $('.dynamicslugerr').addClass('hidden')

})
$(document).on('click', '#pagemodalsave-btn', function () {

    custompagename = $('.customepage_name').val()
    pagetype = $('.pagetype').val().trim()
    selectpage = $('.selectpage').val()
    pageid = $('#page_id').val()
    var pagepath
    var flag = true
    var custompageslug
    if ((pagetype == 'static-page') || (pagetype == 'landing-page')) {


        pagepath = $('.selectpage').val().trim()

        if (selectpage == "") {

            flag = false

            $('.customchooseerr').removeClass('hidden')
        } else {

            $('.customchooseerr').addClass('hidden')
        }

    }
    templateid = $('.templateid').val()
    // console.log(pagepath, pagetype, "valuess")

    custompagename = $('.dynamicpage_name').val()
    custompageslug = $('.dynamicpage_slug').val()


    if ((custompagename == "")) {


        $('.dynamicnameerr').text('*Please Enter Page name').removeClass('hidden')
    }

    if (pagetype != "block-page") {

        if ((custompageslug == "")) {

            $('.dynamicslugerr').text('*Please Enter Page Slug').removeClass('hidden')
        }
    }
    isDuplicate = PageDuplicate(custompagename, pageid)



    if ((!isDuplicate)) {

        $('.dynamicnameerr').text('*Page Name Already Exists').removeClass('hidden')
    }
    if (pagetype != "block-page") {

        SlugDuplicate = PageSlugDuplicate(custompageslug, pageid)

        if ((!SlugDuplicate)) {

            $('.dynamicslugerr').text('*Slug Name Already Exists').removeClass('hidden')
        }
    }

    metatitle = $('#metatitle').val()
    metadesc = $('#metadesc').val()
    metakeywords = $('#metakey').val()
    metaslug = $('#metaslug').val()



    if (custompagename != "" && flag && isDuplicate &&
        (pagetype == "block-page" || (custompageslug != "" && SlugDuplicate))) {
        $.ajax({
            url: "/admin/website/pages/savepagedata",
            type: "POST",
            async: false,
            data: { "pageid": pageid, "page_name": custompagename, "page_slug": custompageslug, "pagetype": pagetype, "pagepath": pagepath, "webid": templateid, csrf: $("input[name='csrf']").val(), "meta_title": metatitle, "meta_description": metadesc, "meta_keywords": metakeywords, "meta_slug": metaslug, "structureid": $("input[id='structureid']").val(), "group_id": $("input[id='group_id']").val(), "parent_page_id": $("input[id='parent_page_id']").val() },
            datatype: "json",
            caches: false,
            success: function (data) {

                console.log("pageeeee", data);


                if ((pagetype == 'static-page') || (pagetype == "landing-page")) {

                    window.location.href = "/admin/website/pages/" + data.struturedetails.StructureSlug + "/" + data.page.Slug + "/" + data.page.Id
                } else if ((pagetype == 'editor-page') || (pagetype = 'block-page')) {
                    window.location.href = "/admin/website/pages/" + data.struturedetails.StructureSlug + "/" + data.page.Slug + "/" + data.page.Id
                }


            }
        })
    }
})

$(document).on('click', '.pagecancelbtn', function () {


    $('.dynamicpage_name').val("")
    $('.dynamicpage_slug').val("")
    $('.selectpage').val("")
    $('#page_id').val("")
    $('.dynamicnameerr').addClass('hidden')
    $('.dynamicslugerr').addClass('hidden')



})
function PageDuplicate(pagename, pageid) {

    var isDuplicate = true;
    $.ajax({
        url: "/admin/website/pages/checkpagename",
        type: "POST",
        async: false,
        data: {
            "pageid": pageid,
            "page_name": pagename,
            "webid": templateid = $('.templateid').val(),
            csrf: $("input[name='csrf']").val()
        },
        datatype: "json",
        cache: false,
        success: function (data) {
            var result = data.trim();

            console.log(result, "resulttt")
            if (result == 'true') {
                isDuplicate = false;
            }
        }
    });

    return isDuplicate
}

function PageSlugDuplicate(pagename, pageid) {

    var isDuplicate = true;
    $.ajax({
        url: "/admin/checkduplicateroute",
        type: "POST",
        async: false,
        data: {
            "product_id": pageid,
            "slug_name": pagename,
            "module_name": "Pages",
            "structureid": $("input[id='structureid']").val(),
            "group_id": $("input[id='group_id']").val(),
            "parent_page_id": $("input[id='parent_page_id']").val(),
            csrf: $("input[name='csrf']").val()
        },
        datatype: "json",
        cache: false,
        success: function (data) {
            var result = data.trim();

            console.log(result, "resulttt")
            if (result == 'true') {
                isDuplicate = false;
            }
        }
    });

    return isDuplicate
}

$(document).on('click', '.createpage', function () {

    $('.pagetitle').text('Add New Page')
    $('#pagemodalsave-btn').text('Add Page')
})
$(document).on('click', '.createpagebtn', function () {

    $('.pagetitle').text('Add New Page')
    $('#pagemodalsave-btn').text('Add Page')

    pagename = $(this).siblings('input').val().trim()

    templateid = $('.templateid').val()

    var currentPageId = $(this).data('currentpageid');
    metatitle = $('#metatitle').val()
    metadesc = $('#metadesc').val()
    metakeywords = $('#metakey').val()
    metaslug = $('#metaslug').val()

    if (pagename == "") {

        $(this).siblings('.nameerr').text('Please Enter Page name').removeClass('hidden')
    } else if (pageNameExists(pagename, currentPageId)) {
        $(this).siblings('.nameerr').text('Page name already exists').removeClass('hidden');
    } else {
        $.ajax({
            url: "/admin/website/pages/savepagedata",
            type: "POST",
            async: false,
            data: { "page_name": pagename, "webid": templateid, csrf: $("input[name='csrf']").val(), "meta_title": metatitle, "meta_description": metadesc, "meta_keywords": metakeywords, "meta_slug": metaslug },
            datatype: "json",
            caches: false,
            success: function (data) {
                console.log(data, data.page.Name, "data");

                window.location.href = "/admin/website/pages/editpage/" + data.page.Id

                // var str = `<div class="flex items-center hover:bg-[#F5F5F5]">
                //             <a href="/admin/website/pages/editpage/`+data.page.Id+`?webid=`+templateid+`" class="pagename-link text-[14px] grow font-light leading-[15px] text-[#282322] p-[16px_20px] block">` + data.page.Name + `</a>
                //             <a href="javascript:void(0);" class="editpagename shrink-0 px-3 py-[20px] hover:bg-[#e1e1e1]">
                //               <img src="/public/img/edit-event.svg" alt="" class="w-[1rem]">
                //             </a>
                //              <input type="text" class="pagename-input text-[14px] font-light leading-[18px] placeholder:text-[#757575] w-full hidden" value="` + data.page.Name + `">
                //             <a href="javascript:void(0)" data-id="` + data.page.Id + `" class="editpagebtn text-[13px] px-3 py-[20px] font-normal leading-[16px] text-[#10A37F] hidden">Save</a>

                //             <p class="nameerr relative bottom-0 hidden text-[#F26674] text-xs mt-1">Please Enter Page Name</p>
                //           </div>`;

                // $('.pages-container').append(str);

                // // Optional: clear input and hide input form
                // $('.createpagediv input').val('');
                // $('.createpagediv').addClass('hidden');
            }
        })
    }
})


$(document).on('click', '.editpagename', function () {

    $('.pagetitle').text('Edit Page')
    $('#pagemodalsave-btn').text('Update Page')
    pageid = $(this).attr('data-id')
    pagename = $(this).attr('data-pagename')
    pagepath = $(this).attr('data-path')
    pagetype = $(this).attr('data-type').trim()
    pageslug = $(this).attr('data-slug')
    $('#page_id').val(pageid)



    if (pagetype == "static-page") {

        //    $('#profile-tab').addClass('active')
        //    $('#profile-tab-pane').removeClass('active')

        $('.customselectpage').val(pagepath)
        $('#profile-tab').trigger('click')
        $('#radio1').prop('checked', true).trigger('change');
        $('.staticpagedropdown').removeClass('hidden')
        $('.landingpagedropdown').addClass('hidden')

    } else if (pagetype == "landing-page") {


        $('.landingselectpage').val(pagepath)
        $('#landing-page').trigger('click')
        $('#radiolanding').prop('checked', true).trigger('change');
        $('.staticpagedropdown').addClass('hidden')
        $('.landingpagedropdown').removeClass('hidden')

    } else if (pagetype == "block-page") {



        $('.blockradio').trigger('click')
        $('#radioblock').prop('checked', true).trigger('change');
        $('.staticpagedropdown').addClass('hidden')
        $('.landingpagedropdown').addClass('hidden')

    } else {

        // $('#profile-tab-pane').addClass('active')
        //  $('#profile-tab').removeClass('active')

        $('#home-tab').trigger('click')
        $('#radio').prop('checked', true).trigger('change');
    }
    $('.pagetype').val(pagetype)
    $('.dynamicpage_name').val(pagename)
    $('.dynamicpage_slug').val(pageslug)
    $('.selectpage').val(pagepath)



    // $(this).siblings('.pagename-link').addClass('hidden');
    // $(this).siblings('div').children('.pagename-input').removeClass('hidden').focus();
    // $(this).addClass('hidden');
    // $(this).siblings('.editpagebtn').removeClass('hidden');
});

$(document).on('click', '.editpagebtn', function () {
    var newName = $(this).siblings('.newdiv').find('.pagename-input').val();
    var pageid = $(this).attr('data-id');
    var $btn = $(this);

    var currentPageId = $(this).data('currentpageid');
    $btn.siblings('.newdiv').find('.nameerr').addClass('hidden');
    templateid = $('.templateid').val()
    metatitle = $('#metatitle').val()
    metadesc = $('#metadesc').val()
    metakeywords = $('#metakey').val()
    metaslug = $('#metaslug').val()
    if (newName == "") {


        $btn.siblings('.newdiv').find('.nameerr').text('Please Enter Page Name').removeClass('hidden');
    } else if (pageNameExists(newName, currentPageId)) {
        $btn.siblings('.newdiv').find('.nameerr').text('Page name already exists').removeClass('hidden');
    } else {
        $.ajax({
            url: "/admin/website/pages/savepagedata",
            type: "POST",
            async: false,
            data: { "page_name": newName, "webid": templateid, "pageid": pageid, csrf: $("input[name='csrf']").val(), "meta_title": metatitle, "meta_description": metadesc, "meta_keywords": metakeywords, "meta_slug": metaslug },
            datatype: "json",
            cache: false,
            success: function (data) {
                setCookie("get-toast", "Page Created Successfully")
                window.location.href = "/admin/website/pages/editpage/" + data.page.Id
                // $btn.siblings('.pagename-link').text(newName);
                // $btn.siblings('.newdiv').find('.pagename-input').addClass('hidden');
                // $btn.addClass('hidden');
                // $btn.siblings('.editpagename').removeClass('hidden');
                // $btn.siblings('.pagename-link').removeClass('hidden');
            }
        });
    }
});

function pageNameExists(name, currentPageId = null) {
    var exists = false;
    $('.pagename-link').each(function () {
        // Get the page id of this link
        var pageId = $(this).data('pageid');
        // Skip the current editing page
        if (currentPageId && pageId == currentPageId) return true;
        if ($(this).text().trim().toLowerCase() === name.trim().toLowerCase()) {
            exists = true;
            return false; // Stop loop
        }
    });
    return exists;
}

function pageNameExists(name, currentPageId = null) {
    var exists = false;
    $('.pagename-link').each(function () {

        var pageId = $(this).data('pageid');

        if (currentPageId && pageId == currentPageId) return true;
        if ($(this).text().trim().toLowerCase() === name.trim().toLowerCase()) {
            exists = true;
            return false;
        }
    });
    return exists;
}





document.addEventListener('saveChange', function (event) {
    spurtdata = event.detail

    console.log(spurtdata, "spurtdataaa")

    pageid = $('.pageid').val()

    templateid = $('.templateid').val()

    description = spurtdata.html
    metatitle = $('#metatitle').val()
    metadesc = $('#metadesc').val()
    metakeywords = $('#metakey').val()
    metaslug = $('#metaslug').val()


    console.log("checkvaluess", metatitle, metadesc)

    $.ajax({
        url: "/admin/website/pages/savepagedata",
        type: "POST",
        async: false,
        data: { "pageid": pageid, "webid": templateid, "pagedata": description, csrf: $("input[name='csrf']").val(), "meta_title": metatitle, "meta_description": metadesc, "meta_keywords": metakeywords, "page_slug": metaslug },
        datatype: "json",
        cache: false,
        success: function (data) {

            console.log("savepagedatasavepagedata response", data);


            // show toast after response

            let notify_content = `
        <ul class="toast-msg fixed top-[56px] right-[16px] z-[1000] grid gap-[8px]">
            <li>
                <div class="flex max-sm:max-w-[300px] relative items-start gap-[8px] rounded-[2px] p-[12px_20px] border-l-[4px] border-[#278E2B] bg-[#E2F7E3]">

                    <a href="javascript:void(0)" class="absolute right-[8px] top-[8px]" id="cancel-notify">
                        <img src="/public/img/close-toast.svg">
                    </a>

                    <div>
                        <img src="/public/img/toast-success.svg">
                    </div>

                    <div>
                        <h3 class="text-[#278E2B] text-normal leading-[17px] font-normal mb-[5px]">
                            Success
                        </h3>

                        <p class="text-[#262626] text-[12px] font-normal leading-[15px]">
                            Page Updated Successfully
                        </p>

                    </div>

                </div>
            </li>
        </ul>`;


            $(notify_content).insertBefore(".header-rht");


            // remove toast after 5 seconds

            setTimeout(function () {

                $('.toast-msg').fadeOut('slow', function () {
                    $(this).remove();
                });

            }, 5000);



            // redirect after toast display

            // setTimeout(function () {

            //     // window.location.href = "/admin/website/pages/";

            // }, 1500);


        }
    });

    //             setCookie("get-toast", "Page Updated Successfully")
    //             window.location.href = "/admin/website/pages/"

    //         }
})

// }
// )
$(document).on('click', '#pagesave', function () {


    url = window.location.href

    if (url.includes('/createpage')) {

        console.log("checkonee")

        notify_content = `<ul class="fixed top-[56px] right-[16px] z-[1000] pt-3 grid gap-[8px]"><li> <div class="toast-msg flex  max-sm:max-w-[300px] relative items-start gap-[8px] rounded-[2px] p-[12px_20px] border-l-[4px] border-[#FF8964] bg-[#FFF1ED]"> <a href="javascript:void(0)" class="absolute right-[8px] top-[8px]" id="cancel-notify" > <img src="/public/img/close-toast.svg" alt="close"> </a> <div> <img src="/public/img/danger-group-12.svg" alt="toast error"> </div> <div> <h3 class="text-[#FF8964] text-normal leading-[17px] font-normal mb-[5px] ">Warning</h3><p class="text-[#262626] text-[12px] font-normal leading-[15px] ">Please Choose Page</p></div></div> </li></ul> `;
        $(notify_content).insertBefore(".header-rht");
        setTimeout(function () {
            $('.toast-msg').fadeOut('slow', function () {
                $(this).remove();

            });
        }, 5000);
    } else {

        // Static/landing pages do not render the <spurt-editor>, so no
        // getHTML/saveChange flow fires. Save SEO directly for those.
        if (!document.querySelector('#spurt-editor')) {

            pageid = $('.pageid').val()
            templateid = $('.templateid').val()

            metatitle = $('#metatitle').val()
            metadesc = $('#metadesc').val()
            metakeywords = $('#metakey').val()
            metaslug = $('#metaslug').val()

            $.ajax({
                url: "/admin/website/pages/savepagedata",
                type: "POST",
                async: false,
                data: { "pageid": pageid, "webid": templateid, csrf: $("input[name='csrf']").val(), "meta_title": metatitle, "meta_description": metadesc, "meta_keywords": metakeywords, "page_slug": metaslug },
                datatype: "json",
                cache: false,
                success: function (data) {
                    console.log("savepagedata static page seo response", data);
                    let notify_content = `
        <ul class="toast-msg fixed top-[56px] right-[16px] z-[1000] grid gap-[8px]">
            <li>
                <div class="flex max-sm:max-w-[300px] relative items-start gap-[8px] rounded-[2px] p-[12px_20px] border-l-[4px] border-[#278E2B] bg-[#E2F7E3]">
                    <a href="javascript:void(0)" class="absolute right-[8px] top-[8px]" id="cancel-notify">
                        <img src="/public/img/close-toast.svg">
                    </a>

                    <div>
                        <img src="/public/img/toast-success.svg">
                    </div>
                    <div>
                        <h3 class="text-[#278E2B] text-normal leading-[17px] font-normal mb-[5px]">
                            Success
                        </h3>
                        <p class="text-[#262626] text-[12px] font-normal leading-[15px]">
                            Page Updated Successfully
                        </p>
                    </div>
                </div>
            </li>
        </ul>`;
                    $(notify_content).insertBefore(".header-rht");
                    setTimeout(function () {
                        $('.toast-msg').fadeOut('slow', function () {
                            $(this).remove();
                        });
                    }, 5000);
                }
            });

        } else {

            const event = new CustomEvent("getHTML", {
            });
            document.dispatchEvent(event);

        }

    }
})


$(document).on('keyup', '.pagenameinput', function () {

    if ($(this).val() != "") {
        $(this).siblings('.nameerr').addClass("hidden")
    } else {
        $(this).siblings('.nameerr').removeClass("hidden")

    }

})

$("#searchcatlists").keyup(function () {
    var found = false;
    var searchTerm = $(this).val().trim().toLowerCase()


    console.log("isvisible", searchTerm)
    $(".page-dropdownlist ").filter(function () {
        var isVisible = $(this).attr('data-name').toLowerCase().indexOf(searchTerm) > -1;

        console.log("isvisible", isVisible)
        $(this).toggle(isVisible);
        if (isVisible) found = true;
    })
    if (found) {
        $('.pagelistnodata').addClass('hidden');
    } else {
        console.log("checkconditon")
        $('.pagelistnodata').removeClass('hidden');
    }
})

$(document).ready(function () {

    // $(".editor-tabs").addClass("translate-x-full");

    $(".tabclose1").on("click", function () {
        $(".editor-tabs").toggleClass("translate-x-full");
        $(".tabclose2").removeClass("hidden");
        $(".tabclose1").addClass("hidden");
    });

    $(".tabclose2").on("click", function () {
        $(".editor-tabs").toggleClass("translate-x-full");
        $(".tabclose1").removeClass("hidden");
        $(".tabclose2").addClass("hidden");
    });
});

function toggleAccordionindustrydetail(index) {
    console.log("lkjkjk");

    const content = document.getElementById(`content-${index}`);
    const button = document.getElementById(`btn-${index}`);
    const icon = document.getElementById(`icon-${index}`);
    const wrapper = document.querySelector(`.accord-${index}`);

    const minusSVG = `<img src="/picco_template/assets/img/accord-up.svg" alt="">`;
    const plusSVG = `<img src="/picco_template/assets/img/accord-down.svg" alt="">`;

    if (content.style.maxHeight && content.style.maxHeight !== '0px') {
        content.style.maxHeight = '0';
        icon.innerHTML = plusSVG;
        button.classList.remove('active');
        wrapper.classList.remove('active')
    } else {
        content.style.maxHeight = content.scrollHeight + 'px';
        icon.innerHTML = minusSVG;
        button.classList.add('active');
        wrapper.classList.add('active')
    }
}
// 

// JAN 13

function toggleAccordionfaq(index) {
    const content = document.getElementById(`content-${index}`);
    const button = document.getElementById(`btn-${index}`);
    const icon = document.getElementById(`icon-${index}`);
    const wrapper = document.querySelector(`.accord-${index}`);

    const minusSVG = `<img src="/picco_template/assets/img/accord-minus-dark.svg" alt="">`;
    const plusSVG = `<img src="/picco_template/assets/img/accord-plus-dark.svg" alt="">`;

    if (content.style.maxHeight && content.style.maxHeight !== '0px') {
        content.style.maxHeight = '0';
        icon.innerHTML = plusSVG;
        button.classList.remove('active');
        wrapper.classList.remove('active')
    } else {
        content.style.maxHeight = content.scrollHeight + 'px';
        icon.innerHTML = minusSVG;
        button.classList.add('active');
        wrapper.classList.add('active')
    }
}




async function openItem(item) {
    if (!item) return;

    const desc = item.querySelector('.desc');
    if (!desc) return;
    console.log(desc, "desc");

    item.classList.add('industries-titles-right-active');
    desc.classList.add('open-desc');
    console.log(desc, "desc", desc.classList);

    await animateHeight(desc, 0, desc.scrollHeight, OPEN_TIME);
}


//   

async function closeItem(item) {
    if (!item) return;

    const desc = item.querySelector('.desc');
    if (!desc) return;

    await animateHeight(desc, desc.scrollHeight, 0, CLOSE_TIME);

    desc.classList.remove('open-desc');
    item.classList.remove('industries-titles-right-active');
}

// 

const OPEN_TIME = 400;
const CLOSE_TIME = 300;

function animateHeight(el, from, to, duration) {
    return new Promise(resolve => {
        el.style.overflow = 'hidden';
        el.style.maxHeight = from + 'px';
        el.style.transition = `max-height ${duration}ms ease`;

        requestAnimationFrame(() => {
            el.style.maxHeight = to + 'px';
        });

        setTimeout(() => {
            if (to !== 0) el.style.maxHeight = 'none';
            resolve();
        }, duration);
    });
}

// 


$(document).on('click', '.industries_titles_right', async function () {
    console.log('clicked element:', this);

    await openItem(this);
    activeIndex = this;
});

// For carrer page slider

document.addEventListener("DOMContentLoaded", function () {



    const slider = document.getElementById("slider");
    if (!slider) return;
    const slides = slider.children;
    const totalSlides = slides.length;

    const nextBtn = document.getElementById("next");
    const prevBtn = document.getElementById("prev");
    if (!nextBtn || !prevBtn) return;

    let index = 0;
    let interval;
    const slideWidth = 75; // 70% + 5% gap

    function updateSlide() {
        slider.style.transform = `translateX(-${index * slideWidth}%)`;
    }

    function nextSlide() {
        index = (index + 1) % totalSlides;   // 🔁 LOOP
        updateSlide();
    }

    function prevSlide() {
        index = (index - 1 + totalSlides) % totalSlides; // 🔁 LOOP BACK
        updateSlide();
    }
    function resetAutoSlide() {
        clearInterval(interval);
        startAutoSlide();
    }

    nextBtn.addEventListener("click", () => {
        nextSlide();
        resetAutoSlide();
    });

    prevBtn.addEventListener("click", () => {
        prevSlide();
        resetAutoSlide();
    });
});
$(function () {
    const $slider = $('#slider');
    if (!$slider.length) return;
    const $slides = $slider.children();
    const $prev = $('#prev');
    const $next = $('#next');

    let currentIndex = 0;
    const totalSlides = $slides.length;
    const animationSpeed = 1000; // adjust speed here
    let isAnimating = false;

    $slider.css({
        transition: `transform ${animationSpeed}ms ease-in-out`
    });

    function updateSlider() {
        const slideWidth = $slides.outerWidth(true);
        const translateX = -(slideWidth * currentIndex);

        isAnimating = true;
        $slider.css('transform', `translateX(${translateX}px)`);

        setTimeout(() => {
            isAnimating = false;
        }, animationSpeed);
    }

    function goNext() {
        if (isAnimating) return;
        if (currentIndex < totalSlides - 1) {
            currentIndex++;
            updateSlider();
        }
    }

    function goPrev() {
        if (isAnimating) return;
        if (currentIndex > 0) {
            currentIndex--;
            updateSlider();
        }
    }

    // Buttons
    $next.on('click', goNext);
    $prev.on('click', goPrev);

    // Keyboard
    $(document).on('keydown', function (e) {
        if (e.key === "ArrowRight") goNext();
        if (e.key === "ArrowLeft") goPrev();
    });

    // Mouse wheel (one move only)
    $('.relative.overflow-hidden').on('wheel', function (e) {
        e.preventDefault();
        if (isAnimating) return;

        if (e.originalEvent.deltaY > 0) {
            goNext();
        } else {
            goPrev();
        }
    });
});
// ===================

// service detail
// Tab switching functionality for responsive design
function switchTab(tabName) {
    // Remove active class from all tabs
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.remove('active');
        btn.classList.remove('text-[#FFFFFF]', 'bg-[#1D1D1B]', 'border-[#1D1D1B]');
        btn.classList.add('text-[#3B4045]');
    });

    // Hide all tab content
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.add('hidden');
    });

    // Show selected tab content
    const selectedContent = document.getElementById(tabName + '-content');
    if (selectedContent) {
        selectedContent.classList.remove('hidden');
    }

    // Add active class to selected tab
    const selectedTab = document.getElementById(tabName + '-tab');
    if (selectedTab) {
        selectedTab.classList.add('active');
        selectedTab.classList.add('text-[#FFFFFF]', 'bg-[#1D1D1B]', 'border-[#1D1D1B]');
        selectedTab.classList.remove('text-[#3B4045]');
    }
}

// Function to generate slug from text
function generateSlug(text) {
    return text
        .toLowerCase()
        .trim()
        .replace(/[^\w\s-]/g, '')
        .replace(/\s+/g, '-')
        .replace(/-+/g, '-')
        .replace(/^-+|-+$/g, '');
}

$(document).on('keyup', '.dynamicpage_name', function () {
    let name = $(this).val();
    let slugField = $('.dynamicpage_slug');
    const specialCharRegex = /[^\w\s-]/g;

    if (specialCharRegex.test(name)) {
        $(this).siblings('.dynamicnameerr').text('Special characters are not allowed').removeClass('hidden');
    } else {
        $(this).siblings('.dynamicnameerr').addClass('hidden');
    }

    // Always generate slug regardless of special char check
    if (!slugField.data('manual')) {
        let slug = generateSlug(name);
        slugField.val(slug);
    }
});


$(document).on('keyup', '#groupname', function () {
    let name = $(this).val();
    let slugField = $('#groupslug');
    const specialCharRegex = /[^\w\s-]/g;

    if (specialCharRegex.test(name)) {
        $(this).siblings('.dynamicnameerr').text('Special characters are not allowed').removeClass('hidden');
    } else {
        $(this).siblings('.dynamicnameerr').addClass('hidden');
    }

    // Always generate slug regardless of special char check
    if (!slugField.data('manual')) {
        let slug = generateSlug(name);
        slugField.val(slug);
    }
});

$(document).on('keypress', '.dynamicpage_name', function (e) {
    const char = String.fromCharCode(e.which);
    if (!/^[a-zA-Z0-9\-_ ]$/.test(char)) {
        e.preventDefault();
        $('.error-dynamicname').remove();
        const $errorMessage = $('<div class="error-dynamicname text-xs mt-1" style="color: #F26674;">* Only letters, numbers, - and _ are allowed</div>');
        $(this).after($errorMessage);
    } else {
        $('.error-dynamicname').remove();
    }
});

$(document).on('keypress', '.dynamicpage_slug', function (e) {
    const char = String.fromCharCode(e.which);
    if (!/^[a-zA-Z0-9\-_]$/.test(char)) {
        e.preventDefault();
        $('.error-dynamicslug').remove();
        const $errorMessage = $('<div class="error-dynamicslug text-xs mt-1" style="color: #F26674;">* Only letters, numbers, - and _ are allowed</div>');
        $(this).after($errorMessage);
        $(this).data('invalid-pressed', true);
    } else {
        $(this).data('invalid-pressed', false);
        $('.error-dynamicslug').remove();
    }
});

$(document).on('keyup', '.dynamicpage_slug', function () {
    $('.dynamicslugerr').addClass('hidden');
    const val = $(this).val();
    const specialCharRegex = /[^\w\-]/g;

    if (specialCharRegex.test(val)) {
        $(this).val(val.replace(/[^\w\-]/g, ''));
        $('.error-dynamicslug').remove();
        const $errorMessage = $('<div class="error-dynamicslug text-xs mt-1" style="color: #F26674;">* Only letters, numbers, - and _ are allowed</div>');
        $(this).after($errorMessage);
        $(this).data('invalid-pressed', false);
    } else if ($(this).data('invalid-pressed')) {
    } else {
        $('.error-dynamicslug').remove();
    }
    if (val.trim() === '') {
        $(this).data('manual', false);
    } else {
        $(this).data('manual', true);
    }
});

// AFTER:
const carouselTrack = document.querySelector('#carousel-track');
if (carouselTrack) { // ← guard
    const carouselWrapper = carouselTrack.closest('.overflow-hidden');
    if (carouselWrapper) { // ← guard the wrapper too
        carouselWrapper.style.overflowY = 'visible';
        carouselWrapper.addEventListener('wheel', function (e) {
            if (!e.shiftKey) {
                window.scrollBy(0, e.deltaY);
                e.preventDefault();
            }
        }, { passive: false });
    }
}


function fixLinkRowScroll() {

    const linkRows = document.querySelectorAll('a.link-row, button.link-row');

    linkRows.forEach(linkRow => {

        if (linkRow.dataset.scrollFixed) return;
        linkRow.dataset.scrollFixed = 'true';

        const originalOverflow = linkRow.style.overflow;


        linkRow.addEventListener('mouseenter', function () {
            this.style.overflow = 'visible';
            this.style.pointerEvents = 'auto';
            this.classList.add('hover-active');
        });

        linkRow.addEventListener('mouseleave', function () {
            this.style.overflow = originalOverflow || 'hidden';
            this.style.pointerEvents = 'auto';
            this.classList.remove('hover-active');
        });


        linkRow.addEventListener('wheel', function (e) {
            e.stopPropagation();

            window.scrollBy(0, e.deltaY * 2);
        }, { passive: false });

        linkRow.addEventListener('touchmove', function (e) {
            e.stopPropagation();
        }, { passive: true });
    });
}


fixLinkRowScroll();


setInterval(fixLinkRowScroll, 500);

const observer = new MutationObserver(fixLinkRowScroll);
observer.observe(document.body, {
    childList: true,
    subtree: true
});

document.addEventListener('wheel', function (e) {
    const hoveredLink = e.target.closest('a.link-row.hover-active, button.link-row.hover-active');
    if (hoveredLink) {
        return;
    }
}, { passive: true });


/* ================= Complete DnD for Pages + Groups with AJAX ================= */
(function () {
    var draggedItem = null;
    var draggedType = null; // 'page' or 'group'
    var NEST_ZONE = 0.28;

    var container = document.querySelector('.sk-doc-tp');
    if (!container) return;

    function getAllPages() {
        return Array.prototype.slice.call(container.querySelectorAll('.doc-lst'));
    }

    function getAllGroups() {
        return Array.prototype.slice.call(container.querySelectorAll('.doc-group'));
    }

    function clearIndicators() {
        getAllPages().forEach(function (el) {
            el.style.borderTop = ''; el.style.borderBottom = '';
            el.style.outline = ''; el.style.backgroundColor = '';
        });
        getAllGroups().forEach(function (el) {
            el.style.borderTop = ''; el.style.borderBottom = '';
            el.style.outline = ''; el.style.backgroundColor = '';
        });
    }

    function isSameOrDescendant(ancestor, node) {
        for (var cur = node; cur; cur = cur.parentElement) {
            if (cur === ancestor) return true;
        }
        return false;
    }

    function getGroupContainer(h3) {
        var parent = h3.parentElement;
        if (!parent) return null;
        var el = parent.nextElementSibling;
        while (el && !el.classList.contains('group-wrapper')) el = el.nextElementSibling;
        return el;
    }

    function getGroupFlex(groupWrapper) {
        if (!groupWrapper) return null;
        return groupWrapper.previousElementSibling;
    }

    // Flat page map { id -> { slug, parentId, groupId } } used to enforce the
    // same slug-uniqueness rule as page creation: a slug is unique among pages
    // at the same level (direct pages share the root, child pages share their
    // parent, group pages share the group).
    function buildPageMap() {
        var map = {};
        var tree = [];
        var groups = [];
        try {
            var treeEl = document.getElementById('pageTreeData');
            var groupsEl = document.getElementById('pageGroupsData');
            if (treeEl && treeEl.value) tree = JSON.parse(treeEl.value);
            if (groupsEl && groupsEl.value) groups = JSON.parse(groupsEl.value);
        } catch (err) { }
        if (!Array.isArray(tree)) tree = [];
        if (!Array.isArray(groups)) groups = [];
        function walk(list) {
            if (!list) return;
            list.forEach(function (p) {
                if (p && p.Id) {
                    map[p.Id] = {
                        slug: (p.Slug || '').toLowerCase(),
                        parentId: p.ParentId || 0,
                        groupId: p.GroupId || 0
                    };
                }
                walk(p.children || p.Children);
            });
        }
        walk(tree);
        groups.forEach(function (grp) {
            var gid = grp.Id || grp.id || 0;
            var pages = grp.Pages || grp.pages || [];
            pages.forEach(function (p) {
                if (p && p.Id) {
                    map[p.Id] = {
                        slug: (p.Slug || '').toLowerCase(),
                        parentId: p.ParentId || 0,
                        groupId: p.GroupId || gid
                    };
                }
                walk(p.children || p.Children);
            });
        });
        return map;
    }

    var pageMap = buildPageMap();

    function slugConflictAt(dragId, newParentId, newGroupId) {
        var info = pageMap[dragId];
        if (!info || !info.slug) return false;
        for (var id in pageMap) {
            if (id === String(dragId)) continue;
            var p = pageMap[id];
            if (p.slug === info.slug && p.parentId === newParentId && p.groupId === newGroupId) return true;
        }
        return false;
    }

    function updatePageMap(dragId, newParentId, newGroupId) {
        if (pageMap[dragId]) {
            pageMap[dragId].parentId = newParentId;
            pageMap[dragId].groupId = newGroupId;
        }
    }

    function revertDrag(item, origParent, origNext, createdSublist) {
        if (!item) return;
        if (origNext) origParent.insertBefore(item, origNext);
        else origParent.appendChild(item);
        if (createdSublist && createdSublist.parentNode && !createdSublist.querySelector('.doc-lst')) {
            createdSublist.parentNode.removeChild(createdSublist);
        }
        clearIndicators();
    }

    function showDnDErrorToast(msg) {
        $('.toast-msg').remove();
        var notify_content = '<ul class="toast-msg fixed top-[56px] right-[16px] z-[1000] pt-3 grid gap-[8px]"><li> <div class="toast-msg flex max-sm:max-w-[300px] relative items-start gap-[8px] rounded-[2px] p-[12px_20px] border-l-[4px] border-[#FF8964] bg-[#FFF1ED]"> <a href="javascript:void(0)" class="absolute right-[8px] top-[8px]" id="cancel-notify" > <img src="/public/img/close-toast.svg" alt="close"> </a> <div> <img src="/public/img/danger-group-12.svg" alt="toast error"> </div> <div> <h3 class="text-[#FF8964] text-normal leading-[17px] font-normal mb-[5px] ">Warning</h3><p class="text-[#262626] text-[12px] font-normal leading-[15px] ">' + msg + '</p></div></div> </li></ul>';
        $(notify_content).insertBefore('.header-rht');
        setTimeout(function () { $('.toast-msg').fadeOut('slow', function () { $(this).remove(); }); }, 5000);
    }

    function sendReorderAjax(data, callbacks) {
        var csrf = document.querySelector('input[name="csrf"]') ? document.querySelector('input[name="csrf"]').value : '';
        var payload = {
            page_id: +data.dragId || 0,
            target_id: +data.dropId || 0,
            type: data.type || '',
            group_id: +data.groupId || 0
        };
        console.log('DnD payload:', JSON.stringify(payload));
        $.ajax({
            url: "/admin/website/pages/movepage",
            type: "POST",
            contentType: "application/json",
            headers: { 'X-CSRF-Token': csrf },
            data: JSON.stringify(payload),
            datatype: "json",
            cache: false,
            success: function (res) {
                console.log('Move saved', res);
                if (callbacks && typeof callbacks.onSuccess === 'function') callbacks.onSuccess();
            },
            error: function (err) {
                console.error('Move failed', err);
                if (callbacks && typeof callbacks.onFail === 'function') {
                    callbacks.onFail((err && err.responseJSON && err.responseJSON.error) || 'Unable to move page');
                }
            }
        });
    }

    function initPageDnD(li) {
        if (li.dataset.dndInit === 'true') return;
        li.dataset.dndInit = 'true';

        li.setAttribute('draggable', 'true');
        li.querySelectorAll('a').forEach(function (a) { a.setAttribute('draggable', 'false'); });

        li.addEventListener('dragstart', function (e) {
            draggedItem = this; draggedType = 'page';
            e.dataTransfer.effectAllowed = 'move';
            try { e.dataTransfer.setData('text/plain', this.getAttribute('data-id') || ''); } catch (err) { }
            setTimeout(function () { li.style.opacity = '0.4'; }, 0);
            e.stopPropagation();
        });

        li.addEventListener('dragend', function (e) {
            this.style.opacity = ''; clearIndicators();
            draggedItem = null; draggedType = null;
            e.stopPropagation();
        });

        li.addEventListener('dragover', function (e) {
            if (!draggedItem || draggedType !== 'page' || draggedItem === this || isSameOrDescendant(this, draggedItem)) return;
            e.preventDefault(); e.stopPropagation(); e.dataTransfer.dropEffect = 'move';
            var header = this.querySelector(':scope > div.flex') || this;
            var rect = header.getBoundingClientRect();
            var offset = (e.clientY - rect.top) / rect.height;
            clearIndicators();
            if (offset < NEST_ZONE) this.style.borderTop = '2px solid #10A37F';
            else if (offset > 1 - NEST_ZONE) this.style.borderBottom = '2px solid #10A37F';
            else { this.style.outline = '2px dashed #10A37F'; this.style.backgroundColor = 'rgba(16,163,127,0.08)'; }
        });

        li.addEventListener('dragleave', function () {
            this.style.borderTop = ''; this.style.borderBottom = '';
            this.style.outline = ''; this.style.backgroundColor = '';
        });

        li.addEventListener('drop', function (e) {
            if (!draggedItem || draggedType !== 'page' || draggedItem === this || isSameOrDescendant(this, draggedItem)) return;
            e.preventDefault(); e.stopPropagation();
            var item = draggedItem;
            var header = this.querySelector(':scope > div.flex') || this;
            var rect = header.getBoundingClientRect();
            var offset = (e.clientY - rect.top) / rect.height;
            var dragId = item.getAttribute('data-id');
            var dropId = this.getAttribute('data-id');
            var position = 'child';
            var sub = null;
            var createdSublist = null;
            if (offset < NEST_ZONE) {
                position = 'before';
            } else if (offset > 1 - NEST_ZONE) {
                position = 'after';
            } else {
                sub = this.querySelector(':scope > ul.doc-sublist');
                if (!sub) { sub = document.createElement('ul'); sub.className = 'doc-sublist ps-3'; this.appendChild(sub); createdSublist = sub; }
                position = 'child';
            }

            var dropType = 'page';
            var targetParentId = 0;
            var targetGroupId = 0;
            if (position !== 'child') {
                var dragGroup = item.closest('.group-wrapper');
                var targetGroup = this.closest('.group-wrapper');
                if (dragGroup && targetGroup && dragGroup !== targetGroup) {
                    dropType = 'group';
                    targetGroupId = +targetGroup.getAttribute('data-group-id') || 0;
                } else if ((dragGroup && !targetGroup) || (!dragGroup && targetGroup)) {
                    dropType = 'direct';
                } else {
                    dropType = '';
                    var cur = pageMap[dragId];
                    targetParentId = cur ? cur.parentId : 0;
                    targetGroupId = cur ? cur.groupId : 0;
                }
            } else {
                targetParentId = +dropId;
            }

            if (slugConflictAt(dragId, targetParentId, targetGroupId)) {
                this.style.borderTop = ''; this.style.borderBottom = '';
                this.style.outline = ''; this.style.backgroundColor = '';
                clearIndicators();
                showDnDErrorToast('A page with the same slug already exists at this location');
                return;
            }

            var origParent = item.parentNode;
            var origNext = item.nextSibling;
            if (position === 'before') {
                this.before(item);
            } else if (position === 'after') {
                this.after(item);
            } else {
                sub.appendChild(item);
            }
            this.style.borderTop = ''; this.style.borderBottom = '';
            this.style.outline = ''; this.style.backgroundColor = '';

            var sendDropId = dropType === 'group' ? targetGroupId : +dropId;
            var sendGroupId = dropType === 'group' ? targetGroupId : 0;
            setTimeout(function () {
                sendReorderAjax({ dragId: dragId, dropId: sendDropId, type: dropType, groupId: sendGroupId }, {
                    onSuccess: function () { updatePageMap(dragId, targetParentId, targetGroupId); },
                    onFail: function (msg) {
                        revertDrag(item, origParent, origNext, createdSublist);
                        showDnDErrorToast(msg);
                    }
                });
            }, 100);
        });
    }

    function initGroupDnD() {
        getAllGroups().forEach(function (h3) {
            if (h3.dataset.dndInit === 'true') return;
            h3.dataset.dndInit = 'true';

            h3.addEventListener('dragstart', function (e) {
                draggedItem = this; draggedType = 'group';
                e.dataTransfer.effectAllowed = 'move';
                try { e.dataTransfer.setData('text/plain', this.getAttribute('data-id') || ''); } catch (err) { }
                setTimeout(function () { h3.style.opacity = '0.4'; }, 0);
                e.stopPropagation();
            });

            h3.addEventListener('dragend', function (e) {
                this.style.opacity = ''; clearIndicators();
                draggedItem = null; draggedType = null;
                e.stopPropagation();
            });

            // Group reorder + page-into-group drop
            h3.addEventListener('dragover', function (e) {
                if (!draggedItem || draggedItem === this) return;
                var rect = this.getBoundingClientRect();
                var offset = (e.clientY - rect.top) / rect.height;
                e.preventDefault(); e.stopPropagation();
                if (draggedType === 'group') {
                    clearIndicators();
                    if (offset < 0.3) this.style.borderTop = '2px solid #10A37F';
                    else if (offset > 0.7) this.style.borderBottom = '2px solid #10A37F';
                } else {
                    this.style.outline = '2px dashed #10A37F';
                    this.style.backgroundColor = 'rgba(16,163,127,0.08)';
                }
            });

            h3.addEventListener('dragleave', function () {
                this.style.borderTop = ''; this.style.borderBottom = '';
                this.style.outline = ''; this.style.backgroundColor = '';
            });

            h3.addEventListener('drop', function (e) {
                if (!draggedItem || draggedItem === this) return;
                e.preventDefault(); e.stopPropagation();
                this.style.borderTop = ''; this.style.borderBottom = '';
                this.style.outline = ''; this.style.backgroundColor = '';

                var dragId = draggedItem.getAttribute('data-id');
                var dropId = this.getAttribute('data-id');

                if (draggedType === 'group') {
                    var rect = this.getBoundingClientRect();
                    var offset = (e.clientY - rect.top) / rect.height;
                    var dragFlex = draggedItem.parentElement;
                    var dragCont = getGroupContainer(draggedItem);
                    var targetFlex = this.parentElement;
                    if (offset < 0.3) {
                        container.insertBefore(dragFlex, targetFlex);
                        if (dragCont) container.insertBefore(dragCont, targetFlex);
                    } else {
                        container.insertBefore(dragFlex, targetFlex.nextSibling);
                        if (dragCont) container.insertBefore(dragCont, targetFlex.nextSibling);
                    }
                    setTimeout(function () {
                        sendReorderAjax({ dragId: dragId, dropId: dropId, type: '', groupId: '' });
                    }, 100);
                } else {
                    var cont = getGroupContainer(this);
                    if (cont) {
                        var grpId = +dropId;
                        var item = draggedItem;
                        if (slugConflictAt(dragId, 0, grpId)) {
                            clearIndicators();
                            showDnDErrorToast('A page with the same slug already exists at this location');
                            return;
                        }
                        var origParent = item.parentNode;
                        var origNext = item.nextSibling;
                        cont.querySelector('.grp-pages').appendChild(item);
                        setTimeout(function () {
                            sendReorderAjax({ dragId: dragId, dropId: grpId, type: 'group', groupId: grpId }, {
                                onSuccess: function () { updatePageMap(dragId, 0, grpId); },
                                onFail: function (msg) {
                                    revertDrag(item, origParent, origNext, null);
                                    showDnDErrorToast(msg);
                                }
                            });
                        }, 100);
                    }
                }
            });
        });
    }

    // Group wrapper .grp-pages as drop target
    function initGroupWrapperDnD() {
        container.querySelectorAll('.group-wrapper').forEach(function (wrapper) {
            var ul = wrapper.querySelector('.grp-pages');
            if (!ul) return;
            if (ul.dataset.dndInit === 'true') return;
            ul.dataset.dndInit = 'true';

            ul.addEventListener('dragover', function (e) {
                if (!draggedItem || draggedType !== 'page') return;
                if (draggedItem.closest('.group-wrapper') === wrapper) return;
                e.preventDefault(); e.stopPropagation();
            });

            ul.addEventListener('drop', function (e) {
                if (!draggedItem || draggedType !== 'page') return;
                if (draggedItem.closest('.group-wrapper') === wrapper) return;
                e.preventDefault(); e.stopPropagation();
                var item = draggedItem;
                var dragId = item.getAttribute('data-id');
                var grpId = +wrapper.getAttribute('data-group-id');
                if (slugConflictAt(dragId, 0, grpId)) {
                    clearIndicators();
                    showDnDErrorToast('A page with the same slug already exists at this location');
                    return;
                }
                var origParent = item.parentNode;
                var origNext = item.nextSibling;
                this.appendChild(item);
                setTimeout(function () {
                    sendReorderAjax({ dragId: dragId, dropId: grpId, type: 'group', groupId: grpId }, {
                        onSuccess: function () { updatePageMap(dragId, 0, grpId); },
                        onFail: function (msg) {
                            revertDrag(item, origParent, origNext, null);
                            showDnDErrorToast(msg);
                        }
                    });
                }, 100);
            });
        });
    }

    // Drop on container to move page out of group/child → direct page
    container.addEventListener('dragover', function (e) {
        if (!draggedItem) return;
        e.preventDefault();
    });

    function getInsertTarget(e) {
        var items = container.querySelectorAll(':scope > .doc-lst, :scope > .flex, :scope > .group-wrapper');
        var best = null;
        items.forEach(function (el) {
            var rect = el.getBoundingClientRect();
            if (e.clientY >= rect.top && e.clientY <= rect.bottom) {
                var mid = rect.top + rect.height / 2;
                if (e.clientY < mid) best = { ref: el, where: 'before' };
                else best = { ref: el, where: 'after' };
            }
        });
        return best;
    }

    container.addEventListener('drop', function (e) {
        if (!draggedItem) return;
        e.preventDefault();
        var dragId = draggedItem.getAttribute('data-id');
        var target = getInsertTarget(e);

        if (draggedType === 'group') {
            var dragFlex = draggedItem.parentElement;
            var dragCont = getGroupContainer(draggedItem);
            if (target) {
                if (target.where === 'before') {
                    var refEl = target.ref;
                    if (target.ref.classList.contains('group-wrapper')) {
                        refEl = target.ref.previousElementSibling || target.ref;
                    }
                    container.insertBefore(dragFlex, refEl);
                    if (dragCont) container.insertBefore(dragCont, refEl);
                } else {
                    container.insertBefore(dragFlex, target.ref.nextSibling);
                    if (dragCont) container.insertBefore(dragCont, target.ref.nextSibling);
                }
            } else {
                container.appendChild(dragFlex);
                if (dragCont) container.appendChild(dragCont);
            }
            setTimeout(function () {
                sendReorderAjax({ dragId: dragId, dropId: '', type: '', groupId: '' });
            }, 100);
        } else {
            var item = draggedItem;
            if (slugConflictAt(dragId, 0, 0)) {
                clearIndicators();
                showDnDErrorToast('A page with the same slug already exists at this location');
                return;
            }
            var origParent = item.parentNode;
            var origNext = item.nextSibling;
            if (target) {
                if (target.where === 'before') {
                    if (target.ref.classList.contains('group-wrapper')) {
                        var prev = target.ref.previousElementSibling;
                        container.insertBefore(item, prev || target.ref);
                    } else {
                        container.insertBefore(item, target.ref);
                    }
                } else {
                    container.insertBefore(item, target.ref.nextSibling);
                }
            } else {
                container.appendChild(item);
            }
            setTimeout(function () {
                sendReorderAjax({ dragId: dragId, dropId: '', type: '', groupId: '' }, {
                    onSuccess: function () { updatePageMap(dragId, 0, 0); },
                    onFail: function (msg) {
                        revertDrag(item, origParent, origNext, null);
                        showDnDErrorToast(msg);
                    }
                });
            }, 100);
        }
    });

    // Bind all existing and future items
    function bindAll() {
        getAllPages().forEach(initPageDnD);
        initGroupDnD();
        initGroupWrapperDnD();
    }

    bindAll();
    var obs = new MutationObserver(function () { bindAll(); });
    obs.observe(container, { childList: true, subtree: true });
})();

/* Add Page in Group â open modal and set group_id */
$(document).on('click', '.add-page-in-group', function (e) {
    e.preventDefault();
    e.stopPropagation();

    var groupId = $(this).data('group-id');
    $('#group_id').val(groupId);
    var modal = new bootstrap.Modal(document.getElementById('choosepage'));
    modal.show();
});
$('#choosepage').on('hidden.bs.modal', function () {
    $('#group_id').val('');
    $('#parent_page_id').val('');
    $('.pagetitle').text('Add New Page');
    $('#pagemodalsave-btn').text('Add page');
    $('#page_id').val('');
    $('.dynamicpage_name').val('');
    $('.dynamicpage_slug').val('');
    $('.pagetype').val('editor-page');
});


jQuery.validator.addMethod("duplicategroupslug", function (value) {

    var isDuplicate = true;
    $.ajax({
        url: "/admin/website/pages/checkpagegroupduplicateslug",
        type: "POST",
        async: false,
        data: {
            "group_slug": $('#groupslug').val(),
            "structure_id": $('#structureid').val(),
            "group_id": $('#pagegroup_id').val(),
            csrf: $("input[name='csrf']").val()
        },
        datatype: "json",
        cache: false,
        success: function (data) {
            var result = data.trim();
            if (result == 'true') {
                isDuplicate = false;
            }
        }
    });

    return isDuplicate
})

$("#addpagrouppagegrp").validate({

    rules: {

        groupname: {
            required: true,
            maxlength: 40
        },

        groupslug: {
            required: true,
            maxlength: 40,
            duplicategroupslug: true
        }

    },


    messages: {

        groupname: {
            required: "Please enter group name",
            maxlength: "Group name maximum length is 40 characters"
        },


        groupslug: {
            required: "Please enter slug",
            maxlength: "Slug maximum length is 40 characters",
            duplicategroupslug: "* This slug name already exits"
        }

    },


    errorElement: "p",


    errorPlacement: function (error, element) {

        error.addClass("text-[#F26674] text-xs mt-1");

        error.insertAfter(element);

    },


    submitHandler: function (form) {

        form.submit();

    }

});







/* Edit Page Group */
$(document).on('click', '.edit-page-group', function (e) {
    e.preventDefault();
    e.stopPropagation();

    var groupId = $(this).data('group-id');
    var groupName = $(this).data('group-name');
    var groupSlug = $(this).data('group-slug');

    $('#pagegroup_id').val(groupId);
    $('#groupname').val(groupName);
    $('#groupslug').val(groupSlug);
    $('#addpagrouppagegrp').attr('action', '/admin/website/pages/editpagegroup');
    $('#exampleModalLabel').text('Edit Group');

    var modal = new bootstrap.Modal(document.getElementById('addnotes'));
    modal.show();
});

/* Reset create group modal on close */
$('#addnotes').on('hidden.bs.modal', function () {
    if (!$('#pagegroup_id').val()) return;
    $('#addpagrouppagegrp').attr('action', '/admin/website/pages/savepagegroup');
    $('#pagegroup_id').val('');
    $('#groupname').val('');
    $('#groupslug').val('');
    $('#exampleModalLabel').text('Create Group');
});

/* Delete Page Group */
/* Edit Page — open choosepage modal with pre-filled data */
$(document).on('click', '.edit-page', function (e) {
    e.preventDefault();
    e.stopPropagation();

    var pageId = $(this).data('page-id');
    var pageName = $(this).data('pagename');
    var pageSlug = $(this).data('slug');
    var pageType = $(this).data('type');
    var pagePath = $(this).data('path');

    $('#page_id').val(pageId);
    $('.dynamicpage_name').val(pageName);
    $('.dynamicpage_slug').val(pageSlug);
    $('.pagetitle').text('Edit Page');
    $('#pagemodalsave-btn').text('Update Page');

    if (pageType === 'static-page') {
        $('.staticradio').trigger('click');
        $('#radio1').prop('checked', true).trigger('change');
        $('.customselectpage').val(pagePath);
        $('.selectpage').val(pagePath);
    } else if (pageType === 'landing-page') {
        $('.landingradio').trigger('click');
        $('#radiolanding').prop('checked', true).trigger('change');
        $('.landingselectpage').val(pagePath);
        $('.selectpage').val(pagePath);
    } else if (pageType === 'block-page') {
        $('.blockradio').trigger('click');
        $('#radioblock').prop('checked', true).trigger('change');
    } else {
        $('.dynamicradio').trigger('click');
        $('#radio').prop('checked', true).trigger('change');
    }

    $('.pagetype').val(pageType || 'editor-page');

    var modal = new bootstrap.Modal(document.getElementById('choosepage'));
    modal.show();
});

/* Add Child Page — open choosepage modal with parent_page_id */
$(document).on('click', '.add-child-page', function (e) {
    e.preventDefault();
    e.stopPropagation();
    var parentId = $(this).data('parent-id');
    $('#parent_page_id').val(parentId);
    var modal = new bootstrap.Modal(document.getElementById('choosepage'));
    modal.show();
});

/* Clone Page — redirect to clone route */
$(document).on('click', '.clone-page', function (e) {
    e.preventDefault();
    e.stopPropagation();
    window.location.href = $(this).attr('href');
});

/* Delete Page — open delete modal */
$(document).on('click', '.delete-page', function (e) {
    e.preventDefault();
    e.stopPropagation();

    var pageId = $(this).data('page-id');
    var pageName = $(this).closest('.doc-lst').find('.page-link p').text().trim();
    var pageno = new URLSearchParams(window.location.search).get('page');

    // if (pageno == null) {
    //     $('#delid').attr('href', '/admin/website/pages/deletepage/' + pageId);
    // } else {
    $('#delid').attr('href', '/admin/website/pages/deletepage/' + pageId + '?structureid=' + $("#structureid").val());
    // }

    $('.deltitle').text('Delete Page?');
    $('.deldesc').text('Are you sure you want to delete this page');
    $('.delname').text(pageName);
    $('#delid').show();

    var modal = new bootstrap.Modal(document.getElementById('deleteModal'));
    modal.show();
});

$(document).on('click', '.delete-page-group', function (e) {
    e.preventDefault();
    e.stopPropagation();

    var groupId = $(this).data('group-id');
    var groupName = $(this).data('group-name');
    var pageno = new URLSearchParams(window.location.search).get('page');

    // if (pageno == null) {
    //     $('#delid').attr('href', '/admin/website/pages/deletepagegroup?id=' + groupId);
    // } else {
    $('#delid').attr('href', '/admin/website/pages/deletepagegroup?id=' + groupId + '&structureid=' + $("#structureid").val());
    // }

    $('.deltitle').text('Delete Page Group?');
    $('.deldesc').text('Are you sure you want to remove this page group');
    $('.delname').text(groupName);
    $('#delid').show();

    var modal = new bootstrap.Modal(document.getElementById('deleteModal'));
    modal.show();
});


