import type { NextConfig } from "next";

const basePath = process.env.NEXT_PUBLIC_QLYTT_BASE_PATH ?? "/admin";

const nextConfig: NextConfig = {
  output: "export",
  basePath,
  trailingSlash: true,
  images: { unoptimized: true },
  reactStrictMode: true,
  poweredByHeader: false,
  ...(process.env.NODE_ENV === "development"
    ? {
        async rewrites() {
          const api = process.env.QLYTT_DEV_API_URL ?? "http://127.0.0.1:8787";
          return [{ source: "/v1/:path*", destination: `${api}/v1/:path*`, basePath: false }];
        }
      }
    : {})
};

export default nextConfig;
