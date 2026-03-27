import type { NextConfig } from "next";

export const config: NextConfig = {
    output: "standalone",
    cleanDistDir: true,
    trailingSlash: true,
    reactStrictMode: true,
    allowedDevOrigins: ["*"],
    htmlLimitedBots: /.*/,
};

export default config;
