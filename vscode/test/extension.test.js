"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");
const { formatSource, initializeConfig } = require("../extension");
const manifest = require("../package.json");
const { execFileSync } = require("node:child_process");

const executable = process.platform === "win32" ? "ogfmt.exe" : "ogfmt";
const binary = path.resolve(__dirname, "..", "bin", executable);

function workspace(context) {
    const folder = fs.mkdtempSync(path.join(os.tmpdir(), "go formatter "));
    context.after(() => fs.rmSync(folder, { recursive: true, force: true }));
    return folder;
}

function format(source, filename, gap = "blank") {
    return formatSource(binary, source, filename, gap, new AbortController().signal);
}

test("the packaged CLI and VS Code use the same release", () => {
    const version = execFileSync(binary, ["--version"], { encoding: "utf8" });
    assert.equal(version.trim(), manifest.name + " " + manifest.version);
});

test("initialize a workspace and apply edits to ogfmt.json on the next format", async (context) => {
    const folder = workspace(context);
    const config = await initializeConfig(binary, folder);
    const file = path.join(folder, "cats.go");
    const source = "package cats\nfunc send(){\nsave(firstName, lastName, ownerName)\n}";
    assert.deepEqual(JSON.parse(fs.readFileSync(config, "utf8")), {
        maxWidth: 80, indentSize: 4, ignore: [],
    });
    assert.match(await format(source, file), /\n    save\(firstName, lastName, ownerName\)/);
    fs.writeFileSync(config, '{"maxWidth":32,"indentSize":2}');
    await assert.rejects(initializeConfig(binary, folder), /already exists/);
    const formatted = await format(source, file);
    assert.match(formatted, /\n  save\(\n    firstName,\n    lastName,\n    ownerName,\n  \)/);
    assert.equal(await format(formatted, file), formatted);
    const untitled = await formatSource(
        binary, source, undefined, "blank", new AbortController().signal, folder,
    );
    assert.equal(untitled, formatted);
});

test("format the live buffer and leave disk untouched", async (context) => {
    const file = path.join(workspace(context), "cats & dogs.go");
    fs.writeFileSync(file, "old content");
    const formatted = await format('package example\nfunc send(){use(Values{Name:"Miso"})}', file);
    assert.match(formatted, /Values\{\n\t\tName: "Miso",\n\t\}/);
    assert.equal(await format(formatted, file), formatted);
    assert.equal(fs.readFileSync(file, "utf8"), "old content");
});

test("honor folder and filename exclusions without a saved file", async (context) => {
    const folder = workspace(context);
    fs.mkdirSync(path.join(folder, "migrations"));
    fs.writeFileSync(path.join(folder, "ogfmt.json"), '{"ignore":["migrations/","*.pb.go"]}');
    const source = "package  example\r\n";
    assert.equal(await format(source, path.join(folder, "migrations", "cats.go")), source);
    assert.equal(await format(source, path.join(folder, "cats.pb.go")), source);
    assert.equal(await format(source, path.join(folder, "cats.go")), "package example\n");
});

test("pass error spacing settings for untitled Go buffers", async () => {
    const source = "package app\nfunc run(){\nerr := save()\nif err != nil {return}\n}\n";
    assert.match(await format(source), /save\(\)\n\n\tif err/);
    assert.match(await format(source, undefined, "compact"), /save\(\)\n\tif err/);
});

test("invalid Go, broken config and cancellation produce no replacement", async (context) => {
    const folder = workspace(context);
    const file = path.join(folder, "broken.go");
    await assert.rejects(format("package bad\nfunc (", file), /expected/);
    fs.writeFileSync(path.join(folder, "ogfmt.json"), '{"wrong":true}');
    await assert.rejects(format("package app", file), /ogfmt\.json/);
    const cancelled = AbortSignal.abort();
    assert.equal(await formatSource(binary, "package app", file, "blank", cancelled), undefined);
});
