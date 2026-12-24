"use strict";

const { execFileSync } = require("node:child_process");
const { copyFileSync, mkdirSync, rmSync } = require("node:fs");
const path = require("node:path");
const manifest = require("./package.json");

process.chdir(__dirname);

const targets = {
    "darwin-arm64": ["darwin", "arm64"],
    "darwin-x64": ["darwin", "amd64"],
    "linux-x64": ["linux", "amd64"],
    "linux-arm64": ["linux", "arm64"],
    "linux-armhf": ["linux", "arm"],
    "alpine-x64": ["linux", "amd64"],
    "alpine-arm64": ["linux", "arm64"],
    "win32-x64": ["windows", "amd64"],
    "win32-arm64": ["windows", "arm64"],
};
const host = process.platform + "-" + (process.arch === "arm" ? "armhf" : process.arch);
const mode = process.argv[2] || host;
const platforms = Object.keys(targets);

function vsce(...args) {
    const cli = path.resolve("node_modules/@vscode/vsce/vsce");
    execFileSync(process.execPath, [cli, ...args], { stdio: "inherit" });
}

function artifact(target) {
    return "dist/" + manifest.name + "-" + target + "-" + manifest.version + ".vsix";
}

function build(target) {
    if (!Object.hasOwn(targets, target)) throw new Error("Unsupported platform " + target);

    const [platform, architecture] = targets[target];
    const executable = platform === "windows" ? "ogofmt.exe" : "ogofmt";
    mkdirSync("bin", { recursive: true });
    rmSync(platform === "windows" ? "bin/ogofmt" : "bin/ogofmt.exe", { force: true });
    execFileSync("go", [
        "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w",
        "-o", "bin/" + executable, "../cmd/ogofmt",
    ], {
        stdio: "inherit",
        env: {
            ...process.env, GOOS: platform, GOARCH: architecture, CGO_ENABLED: "0",
            ...(architecture === "arm" ? { GOARM: "7" } : {}),
        },
    });
}

if (mode === "publish") {
    vsce("publish", "--packagePath", ...platforms.map(artifact));
} else if (mode === "build") {
    build(host);
} else {
    mkdirSync("dist", { recursive: true });
    copyFileSync("../LICENSE", "LICENSE");
    copyFileSync("../CHANGELOG.md", "CHANGELOG.md");

    // Leave the native executable in bin for local extension development.
    const selected = mode === "all" ? platforms.filter(target => target !== host).concat(host) : [mode];
    for (const target of selected) {
        build(target);
        vsce("package", "--target", target, "--no-dependencies", "--out", artifact(target));
    }
}
