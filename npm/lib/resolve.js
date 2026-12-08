"use strict";

const crypto = require("node:crypto");
const os = require("node:os");
const path = require("node:path");

const DEFAULT_REPO = "zzayne/theworld";

const TARGETS = {
  "darwin:arm64": { goos: "darwin", goarch: "arm64", ext: "tar.gz", binary: "theworld" },
  "darwin:x64": { goos: "darwin", goarch: "amd64", ext: "tar.gz", binary: "theworld" },
  "linux:arm64": { goos: "linux", goarch: "arm64", ext: "tar.gz", binary: "theworld" },
  "linux:x64": { goos: "linux", goarch: "amd64", ext: "tar.gz", binary: "theworld" },
  "win32:x64": { goos: "windows", goarch: "amd64", ext: "zip", binary: "theworld.exe" },
  "win32:arm64": { goos: "windows", goarch: "arm64", ext: "zip", binary: "theworld.exe" },
};

function resolveTarget(platform = process.platform, arch = process.arch) {
  const key = `${platform}:${arch}`;
  const target = TARGETS[key];
  if (!target) {
    throw new Error(
      `Unsupported platform/arch: ${platform}/${arch}. Build from source with: go install github.com/zzayne/theworld/cmd/theworld@latest`
    );
  }
  const assetName = `theworld_${target.goos}_${target.goarch}.${target.ext}`;
  return { ...target, platform, arch, assetName };
}

function releaseBaseURL(version, env = process.env) {
  if (env.THEWORLD_RELEASE_BASE_URL) {
    return env.THEWORLD_RELEASE_BASE_URL.replace(/\/+$/, "");
  }
  const repo = env.THEWORLD_REPO || DEFAULT_REPO;
  const tag = version.startsWith("v") ? version : `v${version}`;
  return `https://github.com/${repo}/releases/download/${tag}`;
}

function cacheDir(version, target, env = process.env) {
  const root =
    env.THEWORLD_CACHE_DIR ||
    env.XDG_CACHE_HOME ||
    path.join(os.homedir(), ".cache");
  const tag = version.startsWith("v") ? version : `v${version}`;
  return path.join(root, "theworld", tag, `${target.goos}-${target.goarch}`);
}

function parseChecksum(checksumsText, assetName) {
  for (const rawLine of String(checksumsText).split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line) continue;
    const match = line.match(/^([a-fA-F0-9]{64})\s+\*?(.+)$/);
    if (!match) continue;
    if (match[2].trim() === assetName) {
      return match[1].toLowerCase();
    }
  }
  return null;
}

function sha256Hex(buffer) {
  return crypto.createHash("sha256").update(buffer).digest("hex");
}

module.exports = {
  resolveTarget,
  releaseBaseURL,
  cacheDir,
  parseChecksum,
  sha256Hex,
};
