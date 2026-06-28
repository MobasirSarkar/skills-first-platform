import path from "node:path";
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  transpilePackages: ["@skills-first/ui", "@skills-first/api", "@skills-first/schemas"],
  turbopack: {
    root: path.resolve(__dirname, "../../.."),
  },
  webpack: (config) => {
    config.resolve.extensionAlias = {
      ".js": [".ts", ".tsx", ".js", ".jsx"],
    };
    return config;
  },
};

export default nextConfig;
