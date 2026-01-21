import {ProcessVideo, SelectFolder} from '../wailsjs/go/main/App';
import {EventsOn} from '../wailsjs/runtime/runtime';

let selectedPath = "";
const logBox = document.getElementById('logBox');
const progressStatus = document.getElementById('progressStatus');
const urlInput = document.getElementById('urlInput');
const selectFolderBtn = document.getElementById('selectFolderBtn');
const selectedPathSpan = document.getElementById('selectedPath');
const downloadBtn = document.getElementById('downloadBtn');

// 1. Setup Folder Selection
selectFolderBtn.addEventListener('click', async () => {
    try {
        const path = await SelectFolder();
        if (path) {
            selectedPath = path;
            selectedPathSpan.innerText = selectedPath;
        }
    } catch (err) {
        log("Error selecting folder: " + err);
    }
});

// 2. Setup Logging
function log(msg, isError = false) {
    const line = document.createElement('div');
    line.innerText = msg;
    if (isError) line.style.color = 'red';
    logBox.appendChild(line);
    logBox.scrollTop = logBox.scrollHeight;
    
    // Also update status
    progressStatus.innerText = isError ? "Error" : msg;
}

EventsOn("log", (msg) => log(msg));
EventsOn("error", (msg) => log(msg, true));

// 3. Setup Download
downloadBtn.addEventListener('click', async () => {
    const text = urlInput.value;
    const lines = text.split('\n').filter(line => line.trim() !== "");

    if (lines.length === 0) {
        log("No URLs found.", true);
        return;
    }

    log(`Starting batch download of ${lines.length} items...`);
    downloadBtn.disabled = true;

    for (const url of lines) {
        if (!url.startsWith("http")) continue;
        
        log("------------------------------------------");
        log("Processing: " + url);
        progressStatus.innerText = "Processing...";
        
        try {
            const result = await ProcessVideo(url.trim(), selectedPath);
            log("Result: " + result);
        } catch (err) {
            log("Error calling backend: " + err, true);
        }
    }
    
    log("------------------------------------------");
    log("Batch completed.");
    progressStatus.innerText = "Done";
    downloadBtn.disabled = false;
});
