import { bootstrap } from "./bootstrap/bootstrap.js";
import { loadConfig } from "./bootstrap/config.js";
import { initTheme } from "./theme.js";

async function main() {

  // Apply the persisted theme before waiting
  // for the backend configuration.
  initTheme();

  await loadConfig();

  bootstrap();
}

main();