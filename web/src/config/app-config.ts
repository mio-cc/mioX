import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "mioX",
  version: packageJson.version,
  copyright: `© ${currentYear}, mioX.`,
  meta: {
    title: "mioX — Agent 工作台",
    description: "可自托管的多 Agent 工作台：会话、计划、工具、文件与自动化",
  },
};

/**
 * Protocol-level login username. The Go backend hard-codes this value in
 * `server/auth.go` (`req.Username != "ARTEX"` rejects the request), so it is a
 * credential, not a display string: it must keep matching the server even
 * though the product is branded mioX. Change both sides together.
 */
export const LOGIN_USERNAME = "ARTEX";
