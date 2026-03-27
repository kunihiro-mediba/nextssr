import { check } from "k6";
import http from "k6/http";

import { textSummary } from "https://jslib.k6.io/k6-summary/0.0.2/index.js";
import { htmlReport } from "https://raw.githubusercontent.com/benc-uk/k6-reporter/main/dist/bundle.js";

import { datetime } from "../common.js";
export { options } from "../options.js";

const prefix = "apiHealthcheck";

const baseUrl = __ENV.API_BASE_URL;

export default function test() {
    const res = http.get(`${baseUrl}/`);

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
