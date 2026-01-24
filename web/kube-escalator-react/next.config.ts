import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  output: 'export',
  images: {
    unoptimized: false,
  },
  // Disable Turbopack
  turbopack: {},
};

export default nextConfig;
