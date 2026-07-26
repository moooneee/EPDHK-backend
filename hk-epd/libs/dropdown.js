/**
   * Dropdown
   *
   */
const Dropdown = config => {
    const dropdown = document.querySelector(config.dropdown);
    const button = document.querySelector(config.button);

    /**
     * Arrays of submenu buttons and items
     */

    const dropContent = [];
    const dropSubmenu = dropdown
        .getElementsByClassName("neo-dropdown__content")[0]
        .getElementsByClassName("neo-dropdown__item");
    const dropItems = dropdown
        .getElementsByClassName("neo-dropdown__content")[0]
        .getElementsByClassName("neo-dropdown__link");
    /**
     * The listener on press where the except dropdown
     */

    document.body.addEventListener("click", event => {
        if (!event.target.classList.contains("neo-dropdown__link")) close();
    });

    /**
     * The listener on press main dropdown button
     */

    button.addEventListener("click", event => open(event.target));

    let subMenuListener = event => {
        if (event.target.parentNode.classList.contains("neo-dropdown__content")) {
            return;
        }
        subClose(event.target);
        event.target.parentNode.classList.add("neo-dropdown--active");
    };

    let itemListener = event => {
        closeAllSubmenu();
        event.preventDefault();
    };

    const init = () => {
        for (let i = 0; i < dropSubmenu.length; i++) {
            dropContent.push(
                dropSubmenu[i].getElementsByClassName("neo-dropdown__content")[0]
            );

            /**
             * The listener on nested menu pressed
             */
            dropSubmenu[i].addEventListener("click", subMenuListener, false);
        }

        /**
         * The listener on simple item pressed
         */

        for (let i = 0; i < dropItems.length; i++) {
            if (
                dropItems[i].parentNode.classList.contains("neo-dropdown__content")
            ) {
                dropItems[i].addEventListener("click", itemListener, false);
            }
        }
    };

    /**
     * Open and close the main dropdown
     */

    const open = () => {
        dropdown.classList.add("neo-dropdown--active");
    };

    const close = () => {
        dropdown.classList.remove("neo-dropdown--active");
        closeAllSubmenu();
    };

    const closeAllSubmenu = () => {
        for (let i = 0; i < dropContent.length; i++) {
            dropContent[i].parentNode.classList.remove("neo-dropdown--active");
        }
    };

    /**
     * The action for close other submenu except parent
     */

    const subClose = target => {
        let parents = getParents(target);
        for (let i = 0; i < dropContent.length; i++) {
            dropContent[i].parentNode.classList.remove("neo-dropdown--active");
        }

        for (let i = 0; i < parents.length; i++) {
            parents[i].classList.add("neo-dropdown--active");
        }
    };
    // Get a parent array
    const getParents = function (elem) {
        let parents = [];
        for (; elem && elem !== document; elem = elem.parentNode) {
            if (
                elem.classList.contains("neo-dropdown__item") &&
                elem.classList.contains("neo-dropdown--active")
            ) {
                parents.push(elem);
            }
        }
        return parents;
    };

    return {
        init: init
    };
};
