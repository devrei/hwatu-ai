import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// Each test starts from a fresh page: nothing rendered, nothing saved, and
// <html> as the layout renders it (the default theme).
afterEach(() => {
  cleanup();
  localStorage.clear();
  document.documentElement.dataset.theme = "gold";
});
