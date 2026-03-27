import type { Metadata } from "next";

export const metadata: Metadata = {
    title: "Next.js SSR Example",
    description: "A simple example of server-side rendering with Next.js",
};

export default async function Layout({ children }: { children: React.ReactNode }) {
    return (
        <html lang="ja">
            <head />
            <body>
                {children}
            </body>
        </html>
    );
}
