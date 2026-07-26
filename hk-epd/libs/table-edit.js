(function (API) {
  "use strict";

  /// [edittable]
  /**
   * Edit table
   *
   */
  const EditTable = config => {
    let wrapupcodes = "";
    let widgetApplicationUrl = "";
    // defaultConfig can be extended using extend method
    const defaultConfig = {
      elementSelector: "tbody tr",
      editBtnClass: "js-edit-btn",
      completeBtnClass: "js-complete-btn",
      cancelBtnClass: "js-cancel-btn",
      removeBtnClass: "js-remove-btn",
      elementActiveClass: "--editable",
      standardModeClass: "js-standard-mode",
      editModeClass: "js-edit-mode",
      // 新增 API 配置
      apiEndpoints: {
        getWrapupCode: '/api/getwrapupcode',
        updateCallInfo: '/api/updatecallinfobycaseid'
      },
      // 新增字段配置
      fieldIds: {
        callId: 'call_id',
        wrapupCode: 'wrapup_code',
        title: 'title',
        name: 'name',
        nameCn: 'name_cn',
        telM: 'tel_m',
        telD: 'tel_d',
        telN: 'tel_n',
        fax: 'fax',
        email: 'email'
      }
    };

    const container = document.querySelector(config.el);
    const elements = container.querySelectorAll(defaultConfig.elementSelector);
    const editButtons = container.querySelectorAll(
      "." + defaultConfig.editBtnClass
    );
    const removeButtons = container.querySelectorAll(
      "." + defaultConfig.removeBtnClass
    );
    const completeButtons = container.querySelectorAll(
      "." + defaultConfig.completeBtnClass
    );
    const cancelButtons = container.querySelectorAll(
      "." + defaultConfig.cancelBtnClass
    );

    const fetchWrapupCode = async () => {

      const apiUrl = widgetApplicationUrl + defaultConfig.apiEndpoints.getWrapupCode;

      try {
        const response = await fetch(apiUrl, {
          method: 'GET', // 请求方法
          headers: {
            'Content-Type': 'application/json', // 指定内容类型
          }
        });
        const data = await response.json();
        data.then
        return data;

      } catch (error) {
        console.log(error);
      }

    };

    const prepareWrapupCode = () => {
      let options = "";
      fetchWrapupCode().then(data => {
        options = data;
      })

      return options;
    };

    const generateElement = (element, text) => {
      let htmlEl = "";
      let htmlElStart = "";
      let htmlElOptions = "";
      let htmlElEnd = "";
      switch (element) {
        case "input":
          htmlEl = `<input class="neo-input" value="${text}" />`;
          break;
        case "select":
          console.log("Assign wrapup codes to table's column,", wrapupcodes);
          let options = wrapupcodes;
          htmlElStart = `<div class="neo-select">
            <select name="color">
              <option selected>${text}</option>`;
          htmlElOptions = ``;
          htmlElOptions  += `<option value="(blank)">(blank)</option>`;
          for (let i = 0; i < options.length; i++) {
            htmlElOptions += `<option value="${options[i].name}">${options[i].name}</option>`;
          };
          htmlElEnd = `</select>
          </div>`;

          htmlEl = htmlElStart + htmlElOptions + htmlElEnd;

          break;
      }

      return htmlEl;
    };


    /**
     * init
     *
     * @description Initializes the component by attaching event listeners
     * Returns nothing.
     */
    const init = (data, config) => {
      wrapupcodes = data;
      var epdconfig = hkepduatConfiguration();
      widgetApplicationUrl = epdconfig.widgetuatApplicationUrl;

      console.log("Wrapup codes passed to init, ", wrapupcodes);
      console.log("Widget App Url passed to init, ", widgetApplicationUrl);
      for (let i = 0; i < elements.length; i++) {

        const element = elements[i];
        const editBtn = editButtons[i];
        const cancelBtn = cancelButtons[i];
        const completeBtn = completeButtons[i];

        editBtn.addEventListener("click", event => {
          handleEditEvent(i, event);
        });


        completeBtn.addEventListener("click", event => {
          handleCompleteEvent(i, event);
        });

        cancelBtn.addEventListener("click", event => {
          handleCancelEvent(i, event);
        });

        enableMode(element);
      }

    };

    /**
     * Handle event
     * @param {number} index = item index
     * @param {object} event = event type
     */
    const handleEditEvent = (index, event) => {

      const row = event.target.closest("tr");
      const fields = row.querySelectorAll("td");
      let value = "";

      row.classList.add(defaultConfig.elementActiveClass);
      enableMode(row, "edit");

      Array.prototype.forEach.call(fields, function (el, i) {
        value = el.textContent.trim();

        // if (value.length) {
        let type = el.getAttribute("data-type");
        let id = el.getAttribute("id");
        if (type == "input" || type == "select") {

          el.textContent = "";
          el.setAttribute("data-type", type);
          el.setAttribute("data-value", value);

          let htmlElTitle = "";
          htmlElTitle = `<div class="neo-select">
                          <select>
                          <option selected>${value}</option>
                          <option value="Mr">Mr</option>
                          <option value="Mrs">Mrs</option>
                          <option value="Miss">Miss</option>
                          <option value="Ms">Ms</option>
                          <option value="(blank)">(blank)</option>
                          </select>
                        </div>`;
            if(id == "title"){
              el.insertAdjacentHTML("afterbegin", htmlElTitle);
            }else{
              el.insertAdjacentHTML("afterbegin", generateElement(type, value));
            }
          
        }

        // }
      });
    };

    const handleCompleteEvent = (index, event) => {

      const row = event.target.closest("tr");
      const fields = row.querySelectorAll("td");
      row.classList.remove("neo-table--editable");
      enableMode(row);

      let agent = "";
      let wrapup_code = "";
      let call_id = "";
      let title = "";
      let name = "";
      let name_cn = "";
      let tel_m = "";
      let tel_d = "";
      let tel_n = "";
      let fax = "";
      let email = "";

      Array.prototype.forEach.call(fields, function (el, i) {
        if (el.id === defaultConfig.fieldIds.callId) {
          call_id = el.innerText;
        }
        if (!el.dataset.type) return false;

        let type = el.dataset.type.toLowerCase();
        let element = el.querySelector(type);
        // let value = type === "input" ? element.value : element.options[element.selectedIndex].text;
        // console.log(element)
        let value = element.value;
        el.innerHTML = value;

        // if (el.id === 'agent') {
        //   agent = value;
        // }

        if (el.id === defaultConfig.fieldIds.wrapupCode) {
          wrapup_code = value;
        }

        if (el.id === 'title') {
          title = value;
        }
        if (el.id === 'name') {
          name = value;
        }
        if (el.id === 'name_cn') {
          name_cn = value;
        }
        if (el.id === 'tel_m') {
          tel_m = value;
        }
        if (el.id === 'tel_d') {
          tel_d = value;
        }
        if (el.id === 'tel_n') {
          tel_n = value;
        }
        if (el.id === 'fax') {
          fax = value;
        }
        if (el.id === 'email') {
          email = value;
        }
      });

      console.log("wrapup_code : " + wrapup_code + ", call_id : " + call_id);

      // 调用 REST API
      const apiUrl = widgetApplicationUrl + defaultConfig.apiEndpoints.updateCallInfo;
      const payload = {
        // agent: agent,
        wrapup_code: wrapup_code,
        call_id: call_id,
        title: title,
        name: name,
        name_cn: name_cn,
        tel_m: tel_m,
        tel_d: tel_d,
        tel_n: tel_n,
        fax: fax,
        email: email,
      };

      fetch(apiUrl, {
        method: 'POST', // 请求方法
        headers: {
          'Content-Type': 'application/json', // 指定内容类型
        },
        body: JSON.stringify(payload) // 将JavaScript对象转换为JSON字符串
      })
        .then(response => {
          if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
          }
        })
        .then(data => {
          console.log('Success:', data); // 处理成功的响应
        })
        .catch(error => {
          console.error('Error:', error); // 处理错误
        });

    };

    const handleCancelEvent = (index, event) => {
      const row = event.target.closest("tr");
      const fields = row.querySelectorAll("td");
      row.classList.remove("neo-table--editable");
      enableMode(row);

      Array.prototype.forEach.call(fields, function (el, i) {
        if (!el.dataset.type) return false;
        el.innerHTML = el.dataset.value;
      });
    };

    const enableMode = (element, mode) => {

      element.querySelectorAll(
        "." + defaultConfig.standardModeClass
      )[0].style.display = mode === "edit" ? "none" : "flex";

      element.querySelectorAll(
        "." + defaultConfig.editModeClass
      )[0].style.display = mode === "edit" ? "flex" : "none";
    };

    /**
     * @description Returns init
     */
    return {
      init: init
    };
  };
  /// [edittable]

  API.EditTable = EditTable;
})(window);
