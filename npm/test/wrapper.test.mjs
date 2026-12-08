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

    let downloads = 0;
    let serveTampered = false;
    const server = http.createServer((req, res) => {
      if (req.url === `/${target.assetName}`) {
        downloads++;
        res.writeHead(200, { "content-type": "application/gzip" });
        res.end(archiveBuf);
        return;
      }
      if (req.url === "/checksums.txt") {
        res.writeHead(200, { "content-type": "text/plain" });
        res.end(serveTampered ? tamperedSum : validSum);
        return;
      }
      res.writeHead(404);
      res.end("not found");
    });

    await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
    const port = server.address().port;
    const baseURL = `http://127.0.0.1:${port}`;
    const cacheRoot = path.join(tmp, "cache");
    const env = {
      ...process.env,
      THEWORLD_RELEASE_BASE_URL: baseURL,
      THEWORLD_CACHE_DIR: cacheRoot,
    };
    delete env.THEWORLD_BIN;

    try {
      // First run: downloads, verifies SHA-256, keeps stdout clean
      const r1 = await runNode([launcher, "version"], { env });
      assert.equal(r1.status, 0, r1.stderr);
      assert.equal(r1.stdout.trim(), `theworld ${pkg.version}`);
      assert.match(r1.stderr, /downloading/);
      assert.equal(downloads, 1);

      // Second run: cache hit (zero extra downloads) + valid JSON output on stdout
      const r2 = await runNode([launcher, "freeze", "--format", "json"], {
        cwd: repoRoot,
        env,
      });
      assert.equal(r2.status, 0, r2.stderr);
      assert.equal(downloads, 1, "should reuse cached binary");
      const parsed = JSON.parse(r2.stdout);
      assert.ok(parsed.Verdict, "stdout must be valid pure JSON");

      // Tampered checksum on fresh cache MUST fail before execution
      serveTampered = true;
      const r3 = await runNode([launcher, "version"], {
        env: { ...env, THEWORLD_CACHE_DIR: path.join(tmp, "tampered-cache") },
      });
      assert.notEqual(r3.status, 0);
      assert.match(r3.stderr, /SHA-256 mismatch/);
    } finally {
      server.close();
    }
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
});
