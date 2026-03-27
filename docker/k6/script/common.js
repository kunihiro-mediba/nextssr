export function datetime() {
    const date = new Date();
    return date
        .toISOString()
        .replace(/[-\:\/TZ]/g, "")
        .slice(0, 14);
}
