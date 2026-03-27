import { fetchAPI } from "#lib/fetch.ts";
import type { Information, InformationListItem } from "#types/information.ts";

export async function getInformationList() {
    const data = await fetchAPI<InformationListItem[]>("/information");

    return data;
}

export async function getInformation(id: string) {
    if (!/^[0-9]+$/.test(id)) {
        throw new Error("Invalid ID");
    }

    const data = await fetchAPI<Information>(`/information/${id}`);

    return data;
}
