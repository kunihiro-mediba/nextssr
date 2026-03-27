export async function fetchAPI<T>(path: string, options?: RequestInit): Promise<T | null> {
    const baseUrl = process.env["API_BASE_URL"] ?? null;
    if (!baseUrl) {
        console.error("API_BASE_URL is not defined");
        return null;
    }

    const response = await fetch(`${baseUrl}${path}`, {
        method: "GET",
        ...options,
    });
    if (!response.ok) {
        console.error(`Failed to fetch: ${response.statusText}`, { path, options });
        return null;
    }
    return response.json();
}
