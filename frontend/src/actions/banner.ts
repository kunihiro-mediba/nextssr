import { fetchAPI } from "#lib/fetch.ts";
import type { Banner } from "#types/banner.ts";

type Response = Banner[];

export async function getBanners() {
    const data = await fetchAPI<Response>("/banner");

    return data;
}
