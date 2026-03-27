import { check } from "k6";
import exec from "k6/execution";
import http from "k6/http";

import { textSummary } from "https://jslib.k6.io/k6-summary/0.0.2/index.js";
import { htmlReport } from "https://raw.githubusercontent.com/benc-uk/k6-reporter/main/dist/bundle.js";

import { datetime } from "../common.js";
export { options } from "../options.js";

const prefix = "frontendHome";
const baseUrl = __ENV.FRONTEND_BASE_URL;

export default function test() {
    const token = "token" + `${exec.scenario.iterationInTest}`.padStart(8, "0");
    const headers = {
        "Cookie": "token=" + token,
    };
    const res = http.get(`${baseUrl}/`, { headers });
    check(res, {
        is_status_200: (r) => r.status === 200,
    });
}

export function handleSummary(data) {
    const d = datetime();
    return {
        stdout: textSummary(data),
        [`./report/${prefix}-${d}.html`]: htmlReport(data),
        [`./report/${prefix}-${d}.json`]: JSON.stringify(data),
    };
}
