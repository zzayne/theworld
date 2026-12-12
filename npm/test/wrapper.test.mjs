import test from "node:test";
import assert from "node:assert/strict";
import { execFile, execFileSync } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

function runNode(args, options) {
  return new Promise((resolve) => {
    execFile(process.execPath, args, { encoding: "utf8", ...options }, (err, stdout, stderr) => {
      resolve({ status: err ? (typeof err.code === "number" ? err.code : 1) : 0, stdout, stderr });
    });
  });
}

const require = createRequire(import.meta.url);
const pkg = require("../package.json");
const {
  resolveTarget,
  releaseBaseURL,
  parseChecksum,
  sha256Hex,
} = require("../lib/resolve.js");

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const npmRoot = path.resolve(__dirname, "..");
const repoRoot = path.resolve(npmRoot, "..");
const launcher = path.join(npmRoot, "bin", "theworld.js");

test("resolveTarget maps supported platforms and rejects unsupported ones", () => {
  assert.equal(resolveTarget("darwin", "arm64").assetName, "theworld_darwin_arm64.tar.gz");
  assert.equal(resolveTarget("linux", "x64").assetName, "theworld_linux_amd64.tar.gz");
  assert.equal(resolveTarget("win32", "x64").assetName, "theworld_windows_amd64.zip");
  assert.throws(() => resolveTarget("freebsd", "x64"), /Unsupported platform/);
});

test("releaseBaseURL and parseChecksum", () => {
  assert.equal(
    releaseBaseURL("0.1.0", {}),
    "https://github.com/zzayne/theworld/releases/download/v0.1.0"
  );
  assert.equal(
    releaseBaseURL("0.1.0", { THEWORLD_RELEASE_BASE_URL: "http://127.0.0.1:9999/rel/" }),
    "http://127.0.0.1:9999/rel"
  );
  const hash = "a".repeat(64);
  assert.equal(parseChecksum(`${hash}  theworld_darwin_arm64.tar.gz\n`, "theworld_darwin_arm64.tar.gz"), hash);
  assert.equal(parseChecksum(`${hash}  other.tar.gz\n`, "theworld_darwin_arm64.tar.gz"), null);
});

test("end-to-end download, SHA-256 verify, cache hit, JSON stdout purity, and tamper rejection", async () => {
  const target = resolveTarget();
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "theworld-npm-e2e-"));
  let server;
  try {
    // 1. Build real Go binary and package archive matching GitHub Release format
    const stage = path.join(tmp, "stage");
    fs.mkdirSync(stage);
    const builtBin = path.join(stage, target.binary);
    execFileSync("go", ["build", "-o", builtBin, "./cmd/theworld"], { cwd: repoRoot });

    const archivePath = path.join(tmp, target.assetName);
    execFileSync("tar", ["-C", stage, "-czf", archivePath, target.binary]);
    const archiveBuf = fs.readFileSync(archivePath);
    const validSum = `${sha256Hex(archiveBuf)}  ${target.assetName}\n`;
    const tamperedSum = `${"0".repeat(64)}  ${target.assetName}\n`;

    const checksumFile = path.join(tmp, "checksums.txt");
    const requestsFile = path.join(tmp, "requests");
    fs.writeFileSync(checksumFile, validSum);
    const files = { [target.assetName]: archivePath, "checksums.txt": checksumFile };
    server = http.createServer((req, res) => {
      const name = req.url.slice(1);
      fs.appendFileSync(requestsFile, name + "\n");
      if (!Object.hasOwn(files, name)) {
        res.writeHead(404).end();
        return;
      }
      res.end(fs.readFileSync(files[name]));
    });
    let baseURL;
    const nodeArgs = [];
    try {
      await new Promise((resolve, reject) => {
        server.once("error", reject);
        server.listen(0, "127.0.0.1", resolve);
      });
      baseURL = `http://127.0.0.1:${server.address().port}`;
    } catch (err) {
      if (err.code !== "EPERM" && err.code !== "EACCES") throw err;
      // Sandboxed runners can exercise the same release fixtures at the fetch boundary.
      baseURL = "https://releases.example.test/v0.1.0";
      const fixture = path.join(tmp, "release.cjs");
      fs.writeFileSync(fixture, `
        const fs = require("node:fs");
        const files = JSON.parse(process.env.FIXTURE_FILES);
        global.fetch = async url => {
          const name = new URL(url).pathname.split("/").pop();
          fs.appendFileSync(process.env.FIXTURE_REQUESTS, name + "\\n");
          return url === process.env.THEWORLD_RELEASE_BASE_URL + "/" + name && Object.hasOwn(files, name)
            ? new Response(fs.readFileSync(files[name])) : new Response("", { status: 404 });
        };
      `);
      nodeArgs.push("--require", fixture);
    }
    const env = {
      ...process.env,
      FIXTURE_FILES: JSON.stringify(files),
      FIXTURE_REQUESTS: requestsFile,
      THEWORLD_RELEASE_BASE_URL: baseURL,
      THEWORLD_CACHE_DIR: path.join(tmp, "cache"),
    };
    const launch = (args, options) => runNode([...nodeArgs, launcher, ...args], options);
    const downloads = () => fs.readFileSync(requestsFile, "utf8").split("\n").filter(name => name === target.assetName).length;
    const repo = path.join(tmp, "repo");
    execFileSync("git", ["init", "-q", repo]);
    fs.writeFileSync(path.join(repo, "feature.go"), "package feature\n");
    delete env.THEWORLD_BIN;

    // First run: downloads, verifies SHA-256, keeps stdout clean
    const r1 = await launch(["version"], { env });
    assert.equal(r1.status, 0, r1.stderr);
    assert.equal(r1.stdout.trim(), `theworld ${pkg.version}`);
    assert.match(r1.stderr, /downloading/);
    assert.equal(downloads(), 1);

    // Second run: cache hit (zero extra downloads) + valid JSON output on stdout
    const r2 = await launch(["collect", "--no-sessions"], {
      cwd: repo,
      env,
    });
    assert.equal(r2.status, 0, r2.stderr);
    assert.equal(downloads(), 1, "should reuse cached binary");
    const parsed = JSON.parse(r2.stdout);
    assert.ok(Array.isArray(parsed.files), "stdout must contain the file list");
    assert.ok(parsed.files.length >= 1, "untracked file should be collected");
    assert.match(parsed.snapshot_id, /^v1:[0-9a-f]{64}$/);

    const demo = await launch(["demo", "--lang", "zh", "--out", "-"], { cwd: tmp, env });
    assert.equal(demo.status, 0, demo.stderr);
    assert.match(demo.stdout, /^<!DOCTYPE html>/);
    assert.match(demo.stdout, /为什么两张卡片/);
    assert.match(demo.stdout, /TestCardPreviews/);

    const guide = path.join(tmp, "guide.json");
    fs.writeFileSync(guide, JSON.stringify({
      snapshot_id: parsed.snapshot_id,
      themes: [{ title: "Feature", tour_stops: [{ file: "feature.go" }] }],
    }));
    const shareArgs = ["render", "--share", "--in", guide];
    const preview = await launch([...shareArgs, "--check"], { cwd: repo, env });
    assert.equal(preview.status, 0, preview.stderr);
    assert.match(preview.stdout, /feature\.go.*untracked/);
    const shared = await launch([...shareArgs, "--out", "-"], { cwd: repo, env });
    assert.equal(shared.status, 0, shared.stderr);
    assert.match(shared.stdout, /^<!DOCTYPE html>/);
    assert.match(shared.stdout, /"shared":true/);
    assert.equal(downloads(), 1);

    // Tampered checksum on fresh cache MUST fail before execution
    fs.writeFileSync(checksumFile, tamperedSum);
    const r3 = await launch(["version"], {
      env: { ...env, THEWORLD_CACHE_DIR: path.join(tmp, "tampered-cache") },
    });
    assert.notEqual(r3.status, 0);
    assert.match(r3.stderr, /SHA-256 mismatch/);
  } finally {
    if (server?.listening) await new Promise(resolve => server.close(resolve));
    fs.rmSync(tmp, { recursive: true, force: true });
  }
});
