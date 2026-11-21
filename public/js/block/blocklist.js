$(document).ready(function () {
  var templateId = document.getElementById("templateId").value;
  var form = document.getElementById("blockform");

  /* ============================================================
           HELPERS
        ============================================================ */
  function byId(id) {
    return document.getElementById(id);
  }

  function showToast(type, message) {
    var icon = type === "success" ? "toast-success.svg" : "toast-error.svg";
    var borderColor = type === "success" ? "#278E2B" : "#FF8964";
    var bgColor = type === "success" ? "#E2F7E3" : "#FFF1ED";
    var title = type === "success" ? "Success" : "Error";
    var titleColor = type === "success" ? "#278E2B" : "#FF8964";

    document.querySelectorAll(".block-toast-msg").forEach(function (el) {
      el.remove();
    });

    var html =
      '<ul class="block-toast-msg fixed top-[56px] right-[16px] z-[1000] grid gap-[8px]">' +
      '<li><div class="flex max-sm:max-w-[300px] relative items-start gap-[8px] rounded-[2px] p-[12px_20px] border-l-[4px] border-[' +
      borderColor +
      "] bg-[" +
      bgColor +
      ']">' +
      '<a href="javascript:void(0)" class="absolute right-[8px] top-[8px] cancel-notify">' +
      '<img src="/public/img/close-toast.svg" alt="close"></a>' +
      '<div><img src="/public/img/' +
      icon +
      '" alt="toast"></div>' +
      "<div>" +
      '<h3 class="text-[' +
      titleColor +
      '] text-normal leading-[17px] font-normal mb-[5px]">' +
      title +
      "</h3>" +
      '<p class="text-[#262626] text-[12px] font-normal leading-[15px]">' +
      message +
      "</p>" +
      "</div>" +
      "</div></li>" +
      "</ul>";

    $(html).insertBefore(".header-rht");

    setTimeout(function () {
      $(".block-toast-msg").fadeOut("slow", function () {
        $(this).remove();
      });
    }, 5000);
  }

  $(document).on("click", ".cancel-notify", function () {
    $(this).closest(".block-toast-msg").remove();
  });

  function refreshBlockList() {
    $.ajax({
      url: window.location.href,
      type: "GET",
      cache: false, // disables jQuery's cache
      headers: { "Cache-Control": "no-cache" },
      success: function (html) {
        // Parse the returned HTML
        var $doc = $("<div>").html(html);

        // Try to find #blockGrid by id
        var $newGrid = $doc.find("#blockGrid");
        if (!$newGrid.length) {
          // fallback: query the raw selector on the parsed string
          $newGrid = $(html).filter("#blockGrid");
        }

        if ($newGrid.length) {
          $("#blockGrid").html($newGrid.html());
        } else {
          console.warn("refreshBlockList: #blockGrid not found in response");
        }
      },
      error: function (xhr) {
        console.error("refreshBlockList failed:", xhr.status);
      },
    });
  }

  /* ============================================================
           OPEN CREATE MODAL
           ============================================================ */
  window.resetBlockForm = function () {
    form.action = "/admin/browsetheme/blocksetting/" + templateId + "/create";
    byId("blockid").value = "";
    byId("isactive").value = "1";
    byId("title").value = "";
    byId("html").value = "";
    byId("chennelname").value = "";
    byId("channelids").value = "";
    byId("showgroup").textContent = "Choose Channel";
    byId("coverimg").value = "";
    byId("coverkey").value = "";
    byId("categoryimage").value = "";

    document.querySelectorAll(".select-channel").forEach(function (cb) {
      cb.checked = false;
    });

    byId("blockcoverimg").src = "";
    byId("blockcoverimg").style.display = "none";
    byId("catdel-img").style.display = "none";
    byId("browse").textContent = "Browse";
    byId("browse").style.display = "flex";
    byId("uploadLine").classList.remove("hidden");
    byId("uploadLine").style.display = "";
    byId("uploadFormat").classList.remove("hidden");
    byId("uploadFormat").style.display = "";

    byId("createBlockModalTitle").textContent = "Create Block";
    byId("createblock").style.display = "flex";
    byId("updateblock").style.display = "none";

    if (window.bootstrap && window.bootstrap.Modal) {
      window.bootstrap.Modal.getOrCreateInstance(byId("createModal")).show();
    }
  };

  /* ============================================================
           CHANNEL CHECKBOXES
           ============================================================ */
  $(document).on("change", ".select-channel", function () {
    var ids = [],
      names = [];
    $(".select-channel:checked").each(function () {
      ids.push($(this).attr("data-id"));
      names.push($(this).attr("data-cname"));
    });
    byId("channelids").value = ids.join(",");
    byId("chennelname").value = names.join(",");
    byId("showgroup").textContent = names.length
      ? names.join(", ")
      : "Choose Channel";
    $("#showgroup").addClass("text-bold").removeClass("text-bold-gray");
  });

  /* ============================================================
           IMAGE UPLOAD
           Cover image cropping is handled by the shared cropper in
           /public/js/common.js (same model as pages / channel entries).
           It binds to #categoryimage and writes the cropped base64
           into #coverimg and #blockcoverimg.
           ============================================================ */

  // window.removeBlockImage = function () {
  //     byId('coverimg').value = '';
  //     byId('coverkey').value = '';
  //     byId('categoryimage').value = '';
  //     byId('blockcoverimg').src = '';
  //     byId('blockcoverimg').style.display = 'none';
  //     byId('catdel-img').style.display = 'none';
  //     byId('browse').textContent = 'Browse';
  //     byId('uploadLine').classList.remove('hidden');
  //     byId('uploadFormat').classList.remove('hidden');
  // };

  window.removeBlockImage = function () {
    var coverInput = byId("coverimg");
    var coverKey = byId("coverkey");
    var catInput = byId("categoryimage");
    var img = byId("blockcoverimg");
    var delWrap = byId("catdel-img");
    var browseEl = byId("browse");
    var uploadLine = byId("uploadLine");
    var uploadFmt = byId("uploadFormat");

    if (coverInput) coverInput.value = "";
    if (coverKey) coverKey.value = "";
    if (catInput) catInput.value = "";
    if (img) {
      img.src = "";
      img.style.display = "none";
    }
    if (delWrap) delWrap.style.display = "none";

    // ← THE KEY CHANGE
    if (browseEl) browseEl.style.display = "flex";

    if (uploadLine) uploadLine.classList.remove("hidden");
    if (uploadLine) uploadLine.style.display = "";
    if (uploadFmt) uploadFmt.classList.remove("hidden");
    if (uploadFmt) uploadFmt.style.display = "";
  };
  /* ============================================================
           SUBMIT — create / update, no reload
           ============================================================ */
  var isSubmittingBlock = false;

  window.submitBlockForm = function () {
    if (isSubmittingBlock) return;
    isSubmittingBlock = true;

    var blockId = byId("blockid").value;
    var url = blockId
      ? "/admin/browsetheme/blocksetting/" + templateId + "/update"
      : "/admin/browsetheme/blocksetting/" + templateId + "/create";

    var title = byId("title");
    var html = byId("html");
    var channel = byId("channelids");
    var cover = byId("coverimg");

    if (!title.value.trim()) {
      showToast("error", "Please enter block title.");
      title.focus();
      isSubmittingBlock = false;
      return;
    }
    if (!html.value.trim()) {
      showToast("error", "Please enter block HTML.");
      html.focus();
      isSubmittingBlock = false;
      return;
    }
    if (!channel.value) {
      showToast("error", "Please select a channel.");
      isSubmittingBlock = false;
      return;
    }
    if (!blockId && !cover.value) {
      showToast("error", "Please upload a cover image.");
      isSubmittingBlock = false;
      return;
    }

    var btn = blockId ? byId("updateblock") : byId("createblock");
    var originalText = btn.textContent;
    btn.style.pointerEvents = "none";
    btn.textContent = "Saving...";

    if (byId("template_name"))
      byId("template_name").value = byId("templateName")
        ? byId("templateName").value
        : "";
    if (byId("template_id")) byId("template_id").value = templateId;

    var formData = new FormData(form);

    $.ajax({
      url: url,
      type: "POST",
      data: formData,
      processData: false,
      contentType: false,
      cache: false,
      success: function () {
        if (window.bootstrap && window.bootstrap.Modal) {
          var m = window.bootstrap.Modal.getInstance(byId("createModal"));
          if (m) m.hide();
        }
        showToast(
          "success",
          blockId ? "Block updated successfully" : "Block created successfully",
        );
        refreshBlockList();
      },
      error: function (xhr) {
        var msg = "Failed to save block";
        if (xhr && xhr.status) msg += " (" + xhr.status + ")";
        showToast("error", msg);
      },
      complete: function () {
        btn.style.pointerEvents = "";
        btn.textContent = originalText;
        isSubmittingBlock = false;
      },
    });
  };

  /* ============================================================
           EDIT
           ============================================================ */
  window.editBlock = function (blockId) {
    if (!blockId) {
      showToast("error", "Invalid block ID");
      return;
    }

    $.ajax({
      url:
        "/admin/browsetheme/blocksetting/" + templateId + "/edit?id=" + blockId,
      type: "GET",
      dataType: "json",
      cache: false,
      success: function (data) {
        byId("blockid").value = data.Id || blockId;
        byId("isactive").value =
          data.IsActive !== undefined ? data.IsActive : 1;

        form.action =
          "/admin/browsetheme/blocksetting/" + templateId + "/update";

        byId("title").value = data.Title || "";
        byId("html").value = data.BlockContent || data.BlockHTML || "";

        // Channels
        $(".select-channel").prop("checked", false);
        if (data.ChannelID) {
          var ids = String(data.ChannelID).split(",");
          var names = [];
          ids.forEach(function (id) {
            var $cb = $('.select-channel[data-id="' + id.trim() + '"]');
            if ($cb.length) {
              $cb.prop("checked", true);
              names.push($cb.attr("data-cname"));
            }
          });
          byId("channelids").value = ids.join(",");
          byId("chennelname").value = names.join(",");
          byId("showgroup").textContent = names.length
            ? names.join(", ")
            : "Choose Channel";
          $("#showgroup").addClass("text-bold").removeClass("text-bold-gray");
        }

        // Cover image
        // byId('categoryimage').value = '';
        // if (data.BlockUrl) {
        //     byId('blockcoverimg').src = data.BlockUrl;
        //     byId('blockcoverimg').style.display = 'block';
        //     byId('coverimg').value = data.BlockUrl;
        //     byId('catdel-img').style.display = 'block';

        //     byId('uploadLine').classList.add('hidden');
        //     byId('uploadFormat').classList.add('hidden');
        // } else {
        //     byId('blockcoverimg').src = '';
        //     byId('blockcoverimg').style.display = 'none';
        //     byId('coverimg').value = '';
        //     byId('catdel-img').style.display = 'none';
        //     byId('browse').textContent = 'Browse';
        //     byId('uploadLine').classList.remove('hidden');
        //     byId('uploadFormat').classList.remove('hidden');
        // }
        // Cover image — has image
        var browseEl = byId("browse");
        var uploadLine = byId("uploadLine");
        var uploadFmt = byId("uploadFormat");
        var delImg = byId("catdel-img");

        if (data.BlockUrl) {
          byId("blockcoverimg").src = data.BlockUrl;
          byId("blockcoverimg").style.display = "block";
          byId("coverimg").value = data.BlockUrl;
          if (delImg) delImg.style.display = "block";
          if (browseEl) browseEl.style.display = "none"; // ← HIDE
          if (uploadLine) uploadLine.classList.add("hidden");
          if (uploadFmt) uploadFmt.classList.add("hidden");
        } else {
          // No image — show Browse
          byId("blockcoverimg").src = "";
          byId("blockcoverimg").style.display = "none";
          byId("coverimg").value = "";
          if (delImg) delImg.style.display = "none";
          if (browseEl) browseEl.style.display = "flex"; // ← SHOW
          if (uploadLine) uploadLine.classList.remove("hidden");
          if (uploadLine) uploadLine.style.display = "";
          if (uploadFmt) uploadFmt.classList.remove("hidden");
          if (uploadFmt) uploadFmt.style.display = "";
        }
        byId("createBlockModalTitle").textContent = "Update Block";
        byId("createblock").style.display = "none";
        byId("updateblock").style.display = "flex";

        if (window.bootstrap && window.bootstrap.Modal) {
          window.bootstrap.Modal.getOrCreateInstance(
            byId("createModal"),
          ).show();
        }
      },
      error: function () {
        showToast("error", "Failed to load block");
      },
    });
  };

  /* ============================================================
           DELETE BLOCK
           ============================================================ */

  window.deleteBlock = function (blockId) {
    if (!blockId) {
      showToast("error", "Invalid block ID");
      return;
    }

    var confirmButton = byId("confirmDeleteBtn");
    if (confirmButton) {
      confirmButton.setAttribute("data-blockid", blockId);
      confirmButton.disabled = false;
      confirmButton.textContent = "Delete";
    }

    var modal = byId("deleteConfirmModal");
    if (!modal) return;

    modal.classList.remove("hidden");
    modal.classList.add("flex");
    document.body.classList.add("overflow-hidden");
  };

  window.closeDeleteModal = function () {
    var modal = byId("deleteConfirmModal");
    if (!modal) return;
    modal.classList.add("hidden");
    modal.classList.remove("flex");
    document.body.classList.remove("overflow-hidden");
  };

  $(document).on("click", "#confirmDeleteBtn", function () {
    var blockId = this.getAttribute("data-blockid");
    if (!blockId) {
      showToast("error", "Invalid block ID");
      return;
    }
    performDelete(blockId);
  });

  function performDelete(blockId) {
    if (!blockId) return;

    var templateId = document.getElementById("templateId").value;
    var csrfToken = document.querySelector('input[name="csrf"]')
      ? document.querySelector('input[name="csrf"]').value
      : "";

    var confirmButton = byId("confirmDeleteBtn");
    if (confirmButton) {
      confirmButton.disabled = true;
      confirmButton.textContent = "Deleting...";
    }

    $.ajax({
      url:
        "/admin/browsetheme/blocksetting/" +
        encodeURIComponent(templateId) +
        "/delete?id=" +
        encodeURIComponent(blockId),
      type: "POST",
      data: { csrf: csrfToken },
      cache: false,
      success: function () {
        closeDeleteModal();

        // Remove the card from the DOM immediately (instant feedback)
        var card = document.querySelector('[data-block-id="' + blockId + '"]');
        if (card && card.parentNode) card.parentNode.removeChild(card);

        // If no cards left, show the empty-state
        var grid = document.querySelector("#blockGrid .grid");
        if (!grid || grid.children.length === 0) {
          // easiest: re-fetch the whole grid to get the "No blocks added!" markup
        }

        showToast("success", "Block deleted successfully");
        refreshBlockList(); // re-sync with server (no reload)
      },
      error: function (xhr) {
        console.error("Delete failed", xhr.status, xhr.responseText);
        if (confirmButton) {
          confirmButton.disabled = false;
          confirmButton.textContent = "Delete";
        }
        showToast("error", "Failed to delete block (" + xhr.status + ")");
      },
    });
  }
  /* ============================================================
               TOGGLE STATUS
               ============================================================ */
  window.toggleBlockStatus = function (blockId, checkbox) {
    if (!blockId || !checkbox) return;
    var newStatus = checkbox.checked ? 1 : 0;

    checkbox.disabled = true;

    $.ajax({
      url:
        "/admin/browsetheme/blocksetting/" +
        templateId +
        "/toggle-status?id=" +
        blockId +
        "&isactive=" +
        newStatus,
      type: "POST",
      success: function () {
        checkbox.disabled = false;
      },
      error: function () {
        checkbox.checked = !checkbox.checked;
        checkbox.disabled = false;
        showToast("error", "Failed to update status");
      },
    });
  };

  /* ============================================================
           PREVIEW
           ============================================================ */
  // window.previewBlock = function (title, nameString, profileImg, coverImage, username) {
  //     byId('previewTitle').textContent = title || '';
  //     byId('previewUsername').textContent = username || '';
  //     byId('previewImage').src = coverImage || '';

  //     if (profileImg) {
  //         byId('previewProfileImg').src = profileImg;
  //         byId('previewProfileImg').classList.remove('hidden');
  //         byId('previewNameInitials').textContent = '';
  //     } else {
  //         byId('previewProfileImg').src = '';
  //         byId('previewProfileImg').classList.add('hidden');
  //         byId('previewNameInitials').textContent = nameString || '';
  //     }

  //     byId('blockPreviewModal').classList.remove('hidden');
  //     byId('blockPreviewModal').classList.add('flex');
  // };

  // window.closePreviewModal = function () {
  //     byId('blockPreviewModal').classList.add('hidden');
  //     byId('blockPreviewModal').classList.remove('flex');
  // };

  // $(document).on('click', '#blockPreviewModal', function (e) {
  //     if (e.target === this) closePreviewModal();
  // });

  window.previewBlock = function (
    title,
    nameString,
    profileImagePath,
    coverImage,
    username,
  ) {
    $("#previewTitle").text(title);
    $("#previewUsername").text(username);

    if (profileImagePath && profileImagePath !== "") {
      $("#previewProfileImg")
        .attr("src", profileImagePath)
        .removeClass("hidden");
      $("#previewNameInitials").addClass("hidden").text("");
    } else {
      $("#previewProfileImg").addClass("hidden").attr("src", "");
      $("#previewNameInitials").removeClass("hidden").text(nameString);
    }

    $("#previewImage").attr("src", coverImage);

    if (window.bootstrap && window.bootstrap.Modal) {
      window.bootstrap.Modal.getOrCreateInstance(
        document.getElementById("previewModal"),
      ).show();
    }
  };

  /* ============================================================
           ESC key
           ============================================================ */
  $(document).on("keydown", function (e) {
    if (e.key !== "Escape") return;
    if (!byId("deleteConfirmModal").classList.contains("hidden"))
      closeDeleteModal();
    if (!byId("blockPreviewModal").classList.contains("hidden"))
      closePreviewModal();
  });
});
