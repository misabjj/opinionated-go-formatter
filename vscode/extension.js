"use strict";

const { execFile } = require("node:child_process");
const path = require("node:path");
const { promisify } = require("node:util");

async function initializeConfig(binary, folder) {
    await promisify(execFile)(binary, ["init"], { cwd: folder, windowsHide: true });
    return path.join(folder, "ogfmt.json");
}

function formatSource(binary, source, filename, gap, signal, workspaceFolder) {
    const args = ["--error-gap", gap];
    if (filename) args.push("--stdin-filepath", filename);

    return new Promise((resolve, reject) => {
        const child = execFile(binary, args, {
            cwd: filename ? path.dirname(filename) : (workspaceFolder ?? path.dirname(binary)),
            windowsHide: true,
            maxBuffer: 64 * 1024 * 1024,
            signal,
        }, (error, stdout, stderr) => {
            if (signal.aborted) return resolve(undefined);
            if (error) return reject(new Error(stderr.trim() || error.message));
            resolve(stdout);
        });

        child.stdin.on("error", (error) => {
            // The process may exit early on a config error. Keep its diagnostic.
            if (error.code !== "EPIPE" && !signal.aborted) reject(error);
        });
        child.stdin.end(source);
    });
}

function activate(context) {
    const vscode = require("vscode");
    const executable = process.platform === "win32" ? "ogofmt.exe" : "ogofmt";
    const binary = context.asAbsolutePath(path.join("bin", executable));
    const selector = [
        { language: "go", scheme: "file" },
        { language: "go", scheme: "untitled" },
    ];

    const provider = {
        async provideDocumentFormattingEdits(document, options, token) {
            if (token.isCancellationRequested) return [];

            const { uri, version } = document;
            const source = document.getText();
            const filename = uri.scheme === "file" ? uri.fsPath : undefined;
            const folders = vscode.workspace.workspaceFolders;
            const workspaceFolder = folders?.length === 1 ? folders[0].uri.fsPath : undefined;
            const settings = vscode.workspace.getConfiguration("opinionatedGoFormatter", uri);
            const controller = new AbortController();
            const cancel = token.onCancellationRequested(() => controller.abort());

            try {
                const output = await formatSource(
                    binary, source, filename, settings.get("errorGap", "blank"), controller.signal,
                    workspaceFolder,
                );
                if (token.isCancellationRequested || document.version !== version ||
                    document.isClosed || output === undefined) return [];

                const formatted = document.eol === vscode.EndOfLine.CRLF
                    ? output.replace(/\r?\n/g, "\r\n")
                    : output;
                if (formatted === source) return [];

                const range = new vscode.Range(document.positionAt(0), document.positionAt(source.length));
                return [vscode.TextEdit.replace(range, formatted)];
            } catch (error) {
                if (!token.isCancellationRequested && document.version === version) {
                    vscode.window.showErrorMessage("Opinionated Go Formatter — " + error.message);
                }
                return [];
            } finally {
                cancel.dispose();
            }
        },
    };

    context.subscriptions.push(
        vscode.commands.registerCommand("opinionatedGoFormatter.init", async () => {
            const folders = vscode.workspace.workspaceFolders;
            if (!folders?.length) {
                return vscode.window.showWarningMessage("Open a folder to create ogfmt.json.");
            }
            const folder = folders.length === 1 ? folders[0] :
                await vscode.window.showWorkspaceFolderPick({ placeHolder: "Where should ogfmt.json go?" });
            if (!folder) return;

            try {
                const config = await initializeConfig(binary, folder.uri.fsPath);
                await vscode.window.showTextDocument(vscode.Uri.file(config));
            } catch (error) {
                vscode.window.showErrorMessage(error.stderr?.trim() || error.message);
            }
        }),
        vscode.languages.registerDocumentFormattingEditProvider(selector, provider),
    );
}

module.exports = { activate, formatSource, initializeConfig };
