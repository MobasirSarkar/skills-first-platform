import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  transpilePackages: ["@skills-first/ui", "@skills-first/api", "@skills-first/schemas"],
  experimental: {
    // Enable React 19 features
    ppr: false,
  },
  webpack: (config) => {
    config.resolve.extensionAlias = {
      ".js": [".ts", ".tsx", ".js", ".jsx"],
    };
    return config;
  },
};

export default nextConfig;
