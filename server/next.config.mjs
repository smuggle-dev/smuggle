/** @type {import('next').NextConfig} */
const nextConfig = {
  // Allow large encrypted blobs to be PUT to the route handlers.
  experimental: {
    serverActions: { bodySizeLimit: "50mb" },
  },
};

export default nextConfig;
