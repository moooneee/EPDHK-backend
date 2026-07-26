const Tabs = config => {
  const defaultConfig = {
    tabClass: "neo-tabs__item",
    tabSelector: ".neo-tabs__item",
    tabContainerSelector: ".neo-tabs__nav",
    tabActiveClass: "neo-tabs__item--active",
    tabContentSelector: ".neo-tabs__container",
    tabContentClass: "neo-tabs__container",
    tabContentActiveClass: "neo-tabs__container--active"
  };

  
  const el = document.querySelector(config.el);
  const tabs = el.querySelectorAll(defaultConfig.tabSelector);
  const tabsContent = el.querySelectorAll(defaultConfig.tabContentSelector);
  let tabsSet = [];
  let tabsContentSet = [];
  let activeIndex = 0;

  /**
   * init
   *
   * @description Initializes the component by attaching event listeners to each of the nav items.
   *   Returns nothing.
   */
  const init = () => {
    for (let i = 0; i < tabs.length; i++) {
      handleClick(tabs[i], tabsContent[i], i);
    }
  };

  /**
   * handleClick
   *
   * @description Handles click event listeners on each of the links in the
   *   tab navigation. Returns nothing.
   * @param {HTMLElement} link The link to listen for events on
   * @param {HTMLElement} content Content of link element
   * @param {Number} index The index of that link
   */
  const handleClick = (link, content, index) => {

    tabsSet.push(link);
    tabsContentSet.push(content);

    link.addEventListener("click", function(e) {
      e.preventDefault();
      goToTab(index);
    });
  };


  /**
   * goToTab
   *
   * @description Goes to a specific tab based on index. Returns nothing.
   * @param {Number} index The index of the tab to go to
   */
  const goToTab = index => {
    if (!index) {
      index = getFirstElement();
    }

    if (index !== activeIndex) {
      if (tabsSet[activeIndex]) {
        tabsSet[activeIndex].classList.remove(defaultConfig.tabActiveClass);
        tabsContentSet[activeIndex].classList.remove(
          defaultConfig.tabContentActiveClass
        );
      }

      tabsSet[index].classList.add(defaultConfig.tabActiveClass);
      tabsContentSet[index].classList.add(
        defaultConfig.tabContentActiveClass
      );
      activeIndex = index;
    }
  };

  function getFirstElement() {
    for (let i = 0; i < tabsSet.length; i++) {
      if (tabsSet[i]) {
        return i;
      }
    }

    return;
  }


  /**
   * Returns init and goToTab
   */
  return {
    init: init,
    goToTab: goToTab,
    getFirstElement
  };
};


