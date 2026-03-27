import { fetchAPI } from "#lib/fetch.ts";

interface Response {
    now?: string;
}

export async function getServerTime() {
    const data = await fetchAPI<Response>("/now");
    return data?.now ?? null;
}
