#!/usr/bin/env node
"use strict";

const { execFileSync, spawnSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const pkg = require("../package.json");
const {
  resolveTarget,
  releaseBaseURL,
  cacheDir,
  parseChecksum,
  sha256Hex,
} = require("../lib/resolve");

async function fetchBuffer(url) {
  const res = await fetch(url, {
    redirect: "follow",
    headers: { "user-agent": `theworld-npm/${pkg.version}` },
  });
  if (!res.ok) {
    throw new Error(`Download failed (${res.status}) for ${url}`);
  }
  return Buffer.from(await res.arrayBuffer());
}

function extractArchive(archivePath, destDir, ext) {
  if (ext === "tar.gz") {
    execFileSync("tar", ["-xzf", archivePath, "-C", destDir], { stdio: "pipe" });
    return;
  }
  if (ext === "zip") {
    if (process.platform === "win32") {
      execFileSync(
        "powershell.exe",
        [
          "-NoProfile",
          "-NonInteractive",
          "-Command",
          `Expand-Archive -LiteralPath '${archivePath.replace(/'/g, "''")}' -DestinationPath '${destDir.replace(/'/g, "''")}' -Force`,
        ],
        { stdio: "pipe" }
      );
    } else {
      execFileSync("unzip", ["-oq", archivePath, "-d", destDir], { stdio: "pipe" });
    }
    return;
  }
  throw new Error(`Unsupported archive extension: ${ext}`);
}

async function ensureBinary() {
  if (process.env.THEWORLD_BIN) {
    return process.env.THEWORLD_BIN;
  }
  const target = resolveTarget();
  const dir = cacheDir(pkg.version, target);
  const binPath = path.join(dir, target.binary);
  if (fs.existsSync(binPath)) {
    return binPath;
  }

  fs.mkdirSync(dir, { recursive: true });
  const base = releaseBaseURL(pkg.version);
  const archiveURL = `${base}/${target.assetName}`;
  const checksumsURL = `${base}/checksums.txt`;

  // Always write progress to stderr so stdout stays pure for --format json and MCP stdio.
  process.stderr.write(`theworld: downloading ${target.assetName} (${pkg.version})...\n`);
  const [archiveBuf, checksumsBuf] = await Promise.all([
    fetchBuffer(archiveURL),
    fetchBuffer(checksumsURL),
  ]);

  const expected = parseChecksum(checksumsBuf.toString("utf8"), target.assetName);
  if (!expected) {
    throw new Error(`Checksum entry not found for ${target.assetName} in ${checksumsURL}`);
  }
  const actual = sha256Hex(archiveBuf);
  if (actual !== expected) {
    throw new Error(
      `SHA-256 mismatch for ${target.assetName}: expected ${expected}, got ${actual}`
    );
  }

  const tmpDir = fs.mkdtempSync(path.join(dir, ".extract-"));
  const archivePath = path.join(tmpDir, target.assetName);
  try {
    fs.writeFileSync(archivePath, archiveBuf);
    extractArchive(archivePath, tmpDir, target.ext);
    const extracted = path.join(tmpDir, target.binary);
    if (!fs.existsSync(extracted)) {
      throw new Error(`Archive ${target.assetName} did not contain ${target.binary}`);
    }
    if (process.platform !== "win32") {
      fs.chmodSync(extracted, 0o755);
    }
    try {
      fs.renameSync(extracted, binPath);
    } catch (err) {
      if (!fs.existsSync(binPath)) throw err;
    }
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
  return binPath;
}

async function main() {
  let binPath;
  try {
    binPath = await ensureBinary();
  } catch (err) {
    process.stderr.write(`theworld: ${err.message}\n`);
    process.exit(1);
  }

  const child = spawnSync(binPath, process.argv.slice(2), {
    stdio: "inherit",
    windowsHide: true,
  });
  if (child.error) {
    process.stderr.write(`theworld: failed to execute ${binPath}: ${child.error.message}\n`);
    process.exit(1);
  }
  process.exit(child.status ?? 1);
}

main();
