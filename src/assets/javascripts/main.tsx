if (process.env.NODE_ENV === 'development') {
	require('preact/debug');
}
import { render } from "preact";
import type { Lang } from "./i18n";
import { I18nProvider } from "./i18n";
import App from "./pages/App";

function Root() {
  const initialLang = (window.app.settings?.language ||
    document.documentElement.lang ||
    "en") as Lang;

  return (
    <I18nProvider initialLang={initialLang}>
      <App />
    </I18nProvider>
  );
}

const rootEl = document.getElementById("app");
if (rootEl) {
  render(<Root />, rootEl);
}
