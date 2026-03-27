import { cookies } from "next/headers";

import { fetchAPI } from "#lib/fetch.ts";
import type { User } from "#types/user.ts";

export async function getUser(): Promise<User | null> {
    try {
        const token = (await cookies()).get("token")?.value ?? "";

        const user = await fetchAPI<User>("/user?token=" + encodeURIComponent(token));

        return user;
    } catch (error) {
        console.error("Error fetching user:", error);
        return null;
    }
}
