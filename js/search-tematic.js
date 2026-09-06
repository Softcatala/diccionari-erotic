import rawData from "../data/tematic.json" with { type: "json" };
import { createAutocomplete, normalizeSearchText } from "./autocomplete.js";

// Build the set of names that appear as parents (i.e. headings, not leaf entries).
const parentNames = new Set(rawData.filter((e) => e.parent).map((e) => e.parent));

// Build the search index: leaf entries show their parent as context;
// heading entries (parents) are searchable but shown without context.
const searchIndex = rawData.flatMap((e, i) => {
  if (!e.parent && !parentNames.has(e.name)) {
    return []; // leaf entries with no parent (shouldn't exist, but skip just in case)
  }
  const isHeading = parentNames.has(e.name);
  return [
    {
      id: `e-${i}`,
      isHeading,
      name: e.name,
      parent: e.parent,
      display: isHeading ? e.name : `${e.name} <small>(${e.parent})</small>`,
      search: normalizeSearchText(e.name),
    },
  ];
});

const isMobile = /Android|iPad|iPhone/i.test(navigator.userAgent);

let highlightedEl = null;

function highlightEntry(id) {
  const el = document.getElementById(id);
  if (!el) {
    return null;
  }
  if (highlightedEl) {
    highlightedEl.classList.remove("search-highlight");
  }
  highlightedEl = el;
  requestAnimationFrame(() => el.classList.add("search-highlight"));
  return el;
}

const searchInput = document.getElementById("search-tematic");
if (searchInput) {
  const el = searchInput.closest(".search-form");

  const instance = createAutocomplete({
    containerElement: el,
    inputElement: searchInput,
    displayKey: "display",
    searchKey: "search",
    data: searchIndex,
    filterFunction: (items, _searchTerm, searchTermNormalized) =>
      items.filter((entry) => entry.search.includes(searchTermNormalized)),
    onSelect: (entry) => {
      searchInput.value = "";
      const target = entry.isHeading ? document.getElementById(entry.id) : highlightEntry(entry.id);
      if (isMobile) {
        searchInput.blur();
      }
      setTimeout(
        () => {
          target?.scrollIntoView({ behavior: "instant", block: "start" });
        },
        isMobile ? 300 : 0,
      );
    },
    enableTextSelect: isMobile,
  });

  window.addEventListener("pageshow", () => {
    searchInput.value = "";
    instance.close();
  });
}

const backToTop = document.getElementById("back-to-top");
const scrollThreshold = 300;

setInterval(() => {
  backToTop.classList.toggle("visible", window.scrollY > scrollThreshold);
}, 250);

backToTop.addEventListener("click", (e) => {
  e.preventDefault();
  document.querySelector("section.content").scrollIntoView({ behavior: "instant" });
  if (!isMobile) {
    searchInput?.focus();
  }
});
