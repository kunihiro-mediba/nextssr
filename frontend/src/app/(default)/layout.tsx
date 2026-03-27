import type { Metadata } from "next";

import { getUser } from "#actions/user.ts";
import { Header } from "#components/header.tsx";

export const dynamic = "force-dynamic"; // 常に実行時にレンダリング

export const metadata: Metadata = {
    title: "Members area",
    description: "A simple example of server-side rendering with Next.js",
};

export default async function Layout({ children }: { children: React.ReactNode }) {
    const user = await getUser();

    return (
        <>
            <Header user={user} />
            <main>{children}</main>
        </>
    );
}
