<p align="center"><img src="internal/brand/icon.png" width="96" alt=""></p>
<h1 align="center">TechAIApp</h1>
<p align="center"><b>Local AI for everyone.</b><br>A free, open source desktop app that runs AI on your own computer: chat, translation, meeting minutes, reports, pictures and ready-made workflows.</p>
<p align="center"><a href="#install">Install</a> · <a href="docs/building.md">Build it yourself</a> · <a href="CONTRIBUTING.md">Contribute</a></p>

![The start screen of TechAIApp](docs/images/start.webp)

TechAIApp is made for people who want to get office work done with AI and do not want to learn about models, graphics memory or command lines. It looks at your computer, suggests a model that fits it, downloads it, and from then on works without the internet. The app speaks English and Vietnamese.

## Install

| System | Needs | Download |
|---|---|---|
| Windows | Windows 10 or 11, 64-bit (x64) | [Setup (.exe)](https://github.com/hoangtuananh97/TechAIApp/releases/latest/download/techaiapp-windows-x64-setup.exe) |
| Windows on ARM | NVIDIA RTX Spark, Windows 11 | [Setup (.exe)](https://github.com/hoangtuananh97/TechAIApp/releases/latest/download/techaiapp-windows-arm64-setup.exe), from version 0.1.7 |
| macOS | Apple silicon (M1 or newer), macOS 13.3 or later | [Disk image (.dmg)](https://github.com/hoangtuananh97/TechAIApp/releases/latest/download/techaiapp-mac-arm64.dmg) |
| Linux | Ubuntu 24.04 or later, 64-bit (x64) | [Package (.deb)](https://github.com/hoangtuananh97/TechAIApp/releases/latest/download/techaiapp-ubuntu-amd64.deb) |

The packages are free and have no paid certificate, so Windows and macOS may warn you at the first start. Download them only from the [releases of this project](https://github.com/hoangtuananh97/TechAIApp/releases/latest), where `SHA256SUMS` lists their checksums.

### Windows

1. Open `techaiapp-windows-x64-setup.exe`.
2. If Windows shows "Windows protected your PC", choose **More info**, then **Run anyway**.
3. Follow the steps, then open TechAIApp from the Start menu.

### macOS

1. Open `techaiapp-mac-arm64.dmg` and drag TechAIApp into **Applications**.
2. Open TechAIApp. macOS blocks it the first time: close the message.
3. Go to **System Settings > Privacy & Security**, scroll down and choose **Open Anyway**. This is needed only once.

### Linux (Ubuntu)

In the folder with the downloaded file:

```sh
sudo apt install ./techaiapp-ubuntu-amd64.deb
```

Then open TechAIApp from your list of apps. To remove it: `sudo apt remove techaiapp`.

### Updates

TechAIApp looks for new versions itself. Your data is backed up before a new version changes its format.

## What it does

### It suggests the models that fit your computer

![TechAIApp shows the computer it found](docs/images/computer.webp)

At the first start TechAIApp finds the processor, memory, graphics card and free disk space, and offers models from small to large. A model that is too big for the computer is shown as locked, with the reason. NVIDIA, AMD, Intel and Apple graphics are supported.

### Chat that can read and edit your files

![A chat in which the assistant asks before it edits a contract](docs/images/chat.webp)

- Drop files into the message, or give the assistant a folder. It reads PDF, Word, Excel, CSV, text and Markdown.
- It shows what it wants to change in a file and waits for your OK. The old version is kept.
- Search the web when you switch it on. Each new website is asked for first.
- Speak instead of typing, and have answers read aloud in Vietnamese.
- Create your own assistants with their own instructions, starting from seven templates. Give them knowledge bases, and their answers show which document each point comes from.

### Your day in order

- Say or type what you have to do, one task or many at once. The app takes them apart, sorts them and puts first what comes first.
- Move a task from to do to in progress to done by dragging it. Give it a priority and a day, or accept the day the AI suggests.
- At the end of the day the app writes a report of what was done, what is open and what is overdue. Dates, order and figures come from code, not from the model.
- If you switch it on, a notification reminds you before the time of a task, in the morning, and when the report is ready.

### Reports from your spreadsheets

![A sales report](docs/images/report.webp)

Choose an Excel or CSV file and get a finished report with charts, tables and filters: sales, best sellers, customers, debts, cash and profit, stock, advertising, budget, work progress, attendance and pay, or any other table. The model matches the columns; the numbers are calculated by code, not by the model. Save it as a web page or a PDF.

### Ready-made workflows: 19 on the Mac, 18 on Windows and Linux

![The list of workflows](docs/images/workflows.webp)

| | |
|---|---|
| **Meetings and sound** | Meeting minutes, subtitles for a video |
| **Documents** | Summarize several documents, translate several documents, compare two versions, turn papers into a table, turn applications into a table, turn ID cards into an Excel table (only on the Mac for now), convert documents to PDF |
| **Numbers** | Sales report, cash report, receivables and payables report, work report, compare two tables |
| **Marketing** | One idea as posts for several channels, a post with a picture, edit many pictures the same way, outfits and clips, sort customer feedback |

Several models work one after the other in a workflow, for example speech recognition, correction and a summary. Only one large model is loaded at a time, so an ordinary computer can keep up.

![The workflow editor](docs/images/workflow-editor.webp)

Copy a workflow and change it by dragging its steps, or tell the assistant what should be different. Workflows can be exported to a file and imported on another computer.

### Also in the app

- **Translate** texts and whole Word documents, keeping their layout.
- **Knowledge bases** made from your documents, as plain Markdown pages with search. Questions find documents by their words and, with a small model, by their meaning.
- **Pictures**: create them from a description, or edit them with everyday words.
- **Outfits**: show the clothes of a shop on an AI model, as pictures and short clips.

Making pictures and clips needs an NVIDIA card. The app shows which jobs your computer can do.

## Models

![The page with the models](docs/images/models.webp)

| Job | Models |
|---|---|
| Chat, translation, reports, reading pictures | Gemma 3 and Gemma 4, SEA-LION v5, Qwen3.5, Qwen4 |
| Translation | Hy-MT3 |
| Speech to text | TinyASR for speaking in the chat and for computers without a graphics card, Whisper large-v3 and large-v3 Turbo for recordings |
| Text from scans | PaddleOCR-VL, and Apple's own recognition on a Mac |
| Finding documents by meaning | EmbeddingGemma 300M, Multilingual E5 Small, BGE-M3 |
| Reading aloud | VieNeu-TTS v3 Turbo |
| Pictures and clips | Z-Image Turbo, MiniMax H3 |

Models can also be imported from a folder or a USB stick, for computers without internet. Models have licences of their own, which the app shows. **MiniMax H3 may not be used in the EU, the UK, South Korea and the USA.**

## Privacy

Everything stays on your computer: files, recordings, chats, tasks and results. There is no account and no telemetry. TechAIApp goes online only

- to download a model or a tool that you asked for,
- on a computer with an NVIDIA card: to fetch the faster CUDA engine once (about 500 to 670 MB), by itself after the first model,
- to look for a new version, which you can switch off,
- to get the news from the websites you follow, with their pictures: when you ask for it, or by itself every few hours if you switch that on,
- to search the web or open pages, when you switch it on.

## Something is wrong?

[How to report a problem](docs/reporting-problems.md) says what to look at first and what to send. Security problems: [SECURITY.md](SECURITY.md).

## Build and contribute

TechAIApp is written in Go with [Wails](https://wails.io), React and Tailwind. It runs models with [llama.cpp](https://github.com/ggml-org/llama.cpp), [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) and [ComfyUI](https://github.com/comfyanonymous/ComfyUI).

```sh
git clone https://github.com/hoangtuananh97/TechAIApp && cd TechAIApp
scripts/get-engines.sh mac engines
scripts/build-mac.sh out "$PWD/engines/engine" "$PWD/engines/speech" "$PWD/engines/vectors"
```

[docs/building.md](docs/building.md) has the steps for every system, [CONTRIBUTING.md](CONTRIBUTING.md) how to take part.

## License

TechAIApp is a modified version of [Emree - Local AI](https://github.com/viettranx/emree-app), Copyright 2026 The Emree contributors. Both are licensed under the [Apache License 2.0](LICENSE); [NOTICE](NOTICE) says where the code comes from. The licences of everything that TechAIApp is built with are in [docs/licences.md](docs/licences.md). Names and logos of models and hardware belong to their owners.
