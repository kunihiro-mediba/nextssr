import type { User } from "#types/user.ts";

export function Header({ user }: { user: User | null }) {
    return (
        <header>
            <h1>{user ? "ログイン中" : "未ログイン"}</h1>
        </header>
    );
}
