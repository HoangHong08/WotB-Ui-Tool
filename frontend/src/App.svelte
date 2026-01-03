<script>
	import { onMount } from 'svelte';
	import Explorer from './components/Explorer.svelte';
	import Monaco from './components/Monaco.svelte';
	import Inspector from './components/Inspector.svelte';
	import { SelectFolder, VFSReadFile, VFSWriteFile } from '../wailsjs/go/main/App.js';

	let gameDataPath = '';
	let selectedFile = null;
	let fileContent = '';
	let currentFileType = '';
	let explorerFiles = [];

	onMount(async () => {
		// Initialize app by setting game data path
		try {
			await SelectFolder();
		} catch (err) {
			console.error('Failed to select game data path:', err);
		}
	});

	// Handle file selection from Explorer
	const handleFileSelect = async (file) => {
		selectedFile = file;
		currentFileType = detectFileType(file.path);
		
		try {
			fileContent = await VFSReadFile(file.path);
		} catch (err) {
			console.error('Failed to read file:', err);
			fileContent = '';
		}
	};

	// Handle file save from Monaco
	const handleFileSave = async (content) => {
		if (!selectedFile) return;
		
		try {
			await VFSWriteFile(selectedFile.path, content);
			fileContent = content;
		} catch (err) {
			console.error('Failed to save file:', err);
		}
	};

	// Detect file type based on extension
	function detectFileType(path) {
		const ext = path.substring(path.lastIndexOf('.')).toLowerCase();
		switch (ext) {
			case '.yaml':
			case '.yml':
				return 'yaml';
			case '.webp':
				return 'webp';
			case '.dvpl':
			case '.sc2':
				return 'dvpl';
			case '.json':
				return 'json';
			default:
				return 'text';
		}
	}

	// Update editor content
	const handleEditorChange = (e) => {
		fileContent = e.detail;
	};
</script>

<div class="container">
	<div class="sidebar">
		<Explorer {selectedFile} on:fileselect={(e) => handleFileSelect(e.detail)} />
	</div>

	<div class="editor-pane">
		<div class="tabs">
			{#if selectedFile}
				<div class="tab active">
					{selectedFile.name}
				</div>
			{/if}
		</div>
		<div class="editor-content">
			{#if selectedFile && currentFileType === 'yaml'}
				<Monaco 
					{fileContent}
					language="yaml"
					on:change={handleEditorChange}
					on:save={() => handleFileSave(fileContent)}
				/>
			{:else if selectedFile && currentFileType === 'webp'}
				<div class="preview-placeholder">
					WebP image preview: {selectedFile.name}
				</div>
			{:else if selectedFile}
				<Monaco 
					{fileContent}
					language="text"
					on:change={handleEditorChange}
					on:save={() => handleFileSave(fileContent)}
				/>
			{:else}
				<div class="empty-editor">
					<p>Select a file to begin editing</p>
				</div>
			{/if}
		</div>
	</div>

	<div class="inspector">
		<Inspector {selectedFile} {fileContent} {currentFileType} />
	</div>
</div>

<style>
	:global(:root) {
		--bg-primary: #1e1e1e;
		--bg-secondary: #252526;
		--bg-tertiary: #2d2d30;
		--text-primary: #e0e0e0;
		--text-secondary: #888888;
		--border: #3e3e42;
		--accent: #007acc;
	}

	:global(body) {
		margin: 0;
		padding: 0;
		background-color: var(--bg-primary);
		color: var(--text-primary);
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto',
			'Oxygen', 'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans',
			'Helvetica Neue', sans-serif;
		font-size: 13px;
	}

	.container {
		display: grid;
		grid-template-columns: 20% 50% 30%;
		height: 100vh;
		background-color: var(--bg-primary);
	}

	.sidebar {
		grid-column: 1;
		background-color: var(--bg-secondary);
		border-right: 1px solid var(--border);
		overflow-y: auto;
		display: flex;
		flex-direction: column;
	}

	.editor-pane {
		grid-column: 2;
		display: flex;
		flex-direction: column;
		background-color: var(--bg-primary);
		border-right: 1px solid var(--border);
	}

	.tabs {
		display: flex;
		background-color: var(--bg-secondary);
		border-bottom: 1px solid var(--border);
		height: 35px;
		align-items: center;
		padding: 0 8px;
		gap: 4px;
		overflow-x: auto;
	}

	.tab {
		padding: 0 12px;
		height: 35px;
		display: flex;
		align-items: center;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		border-bottom: 2px solid transparent;
		cursor: pointer;
		white-space: nowrap;
		font-size: 12px;
		border-radius: 3px 3px 0 0;
		transition: background-color 0.2s;
	}

	.tab:hover {
		background-color: var(--bg-secondary);
	}

	.tab.active {
		background-color: var(--bg-primary);
		border-bottom-color: var(--accent);
	}

	.editor-content {
		flex: 1;
		overflow: hidden;
		display: flex;
		flex-direction: column;
	}

	.empty-editor {
		display: flex;
		align-items: center;
		justify-content: center;
		height: 100%;
		color: var(--text-secondary);
		font-size: 14px;
	}

	.preview-placeholder {
		display: flex;
		align-items: center;
		justify-content: center;
		height: 100%;
		color: var(--text-secondary);
		font-size: 14px;
	}

	.inspector {
		grid-column: 3;
		background-color: var(--bg-secondary);
		border-left: 1px solid var(--border);
		overflow-y: auto;
		display: flex;
		flex-direction: column;
	}
</style>
