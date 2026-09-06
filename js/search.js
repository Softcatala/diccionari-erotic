import { createAutocomplete } from "./autocomplete.js";
import terms from "./data/terms.json" with { type: "json" };

const searchInput = document.querySelector('input[type="search"]');
const isMobile = /Android|iPad|iPhone/i.test(navigator.userAgent);

// Match core.FormatTitlePlain: insert a space before a trailing sense number.
function formatTitlePlain(title) {
  const m = title.match(/^(.*?)\s*(\d+)$/);
  if (!m) {
    return title;
  }
  return `${m[1]} ${m[2]}`;
}

function titleFromLemaPath() {
  if (!location.pathname.startsWith("/lema/")) {
    return "";
  }
  const slug = decodeURIComponent(location.pathname.slice(6)).replaceAll("_", " ");
  return formatTitlePlain(slug);
}

const autocompleteInstance = createAutocomplete({
  containerElement: document.querySelector(".search-form"),
  inputElement: searchInput,
  data: terms,
  displayKey: "h",
  searchKey: "s",
  onSelect: (entry) => {
    searchInput.value = entry.d;
    window.location.href = `/lema/${encodeURIComponent(entry.t)}`;
  },
  enableTextSelect: isMobile,
});

window.addEventListener("pageshow", () => {
  searchInput.value = titleFromLemaPath();
  autocompleteInstance.close();

  if (!isMobile) {
    searchInput.select();
  }
});
