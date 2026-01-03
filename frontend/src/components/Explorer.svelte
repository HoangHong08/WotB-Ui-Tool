<script>
	import { onMount, createEventDispatcher } from 'svelte';
	import { VFSListDir } from '../../wailsjs/go/main/App.js';

	export let selectedFile = null;

	const dispatch = createEventDispatcher();

	let files = [];
	let expandedFolders = new Set();
	let rootPath = '';

	onMount(async () => {
		await loadRootDirectory();
	});

	async function loadRootDirectory() {
		try {
			// Start with root
			files = await VFSListDir('');
		} catch (err) {
			console.error('Failed to load directory:', err);
		}
	}

	function toggleFolder(path) {
		if (expandedFolders.has(path)) {
			expandedFolders.delete(path);
		} else {
			expandedFolders.add(path);
		}
		expandedFolders = expandedFolders;
	}

	function selectFile(file) {
		if (!file.isDir) {
			dispatch('fileselect', file);
		}
	}

	function getIndentation(depth) {
		return depth * 16;
	}

	function getFileIcon(type) {
		switch (type) {
			case 'yaml':
				return '{}';
			case 'webp':
				return '🖼';
			case 'dvpl':
				return '📦';
			case 'json':
				return '{}';
			case 'image':
				return '🖼';
			default:
				return '📄';
		}
	}

	function getFileName(file) {
		return file.name;
	}

	function renderFileTree(items = [], depth = 0) {
		return items
			.filter((item) => item.isDir || item.type === 'yaml' || item.type === 'dvpl' || item.type === 'webp')
			.slice(0, 100) // Limit display to prevent slowdown
			.map((item) => ({
				item,
				depth,
				isExpanded: expandedFolders.has(item.path),
			}));
	}
</script>

<div class="explorer">
	<div class="explorer-header">
		<span class="explorer-title">File Explorer</span>
		<button class="explorer-btn" title="Refresh">🔄</button>
	</div>

	<div class="explorer-content">
		{#each renderFileTree(files, 0) as { item, depth, isExpanded } (item.path)}
			<div class="file-item" style="padding-left: {getIndentation(depth)}px">
				{#if item.isDir}
					<button
						class="toggle-btn"
						on:click={() => toggleFolder(item.path)}
						title={isExpanded ? 'Collapse' : 'Expand'}
					>
						{isExpanded ? '▼' : '▶'}
					</button>
					<span class="folder-icon">📁</span>
					<span class="file-name">{getFileName(item)}</span>
				{:else}
					<span class="toggle-placeholder" />
					<span class="file-icon">{getFileIcon(item.type)}</span>
					<button
						class="file-name-btn"
						on:click={() => selectFile(item)}
						class:selected={selectedFile?.path === item.path}
					>
						{getFileName(item)}
					</button>
				{/if}
			</div>

			{#if item.isDir && isExpanded && item.path}
				<!-- Nested folder content would go here in full implementation -->
			{/if}
		{/each}
	</div>
</div>

<style>
	.explorer {
		display: flex;
		flex-direction: column;
		height: 100%;
		background-color: var(--bg-secondary);
	}

	.explorer-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 8px 12px;
		border-bottom: 1px solid var(--border);
		background-color: var(--bg-tertiary);
		height: 35px;
	}

	.explorer-title {
		font-weight: 500;
		font-size: 12px;
		color: var(--text-primary);
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}

	.explorer-btn {
		background: none;
		border: none;
		color: var(--text-secondary);
		cursor: pointer;
		padding: 4px 8px;
		border-radius: 3px;
		transition: background-color 0.2s;
	}

	.explorer-btn:hover {
		background-color: var(--bg-primary);
		color: var(--text-primary);
	}

	.explorer-content {
		flex: 1;
		overflow-y: auto;
		font-size: 13px;
	}

	.file-item {
		display: flex;
		align-items: center;
		height: 22px;
		padding-right: 8px;
		user-select: none;
		transition: background-color 0.1s;
	}

	.file-item:hover {
		background-color: var(--bg-tertiary);
	}

	.toggle-btn {
		width: 20px;
		height: 22px;
		border: none;
		background: none;
		color: var(--text-secondary);
		cursor: pointer;
		padding: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 11px;
	}

	.toggle-btn:hover {
		color: var(--text-primary);
	}

	.toggle-placeholder {
		width: 20px;
		height: 22px;
		display: inline-block;
	}

	.folder-icon,
	.file-icon {
		margin-right: 6px;
		font-size: 14px;
	}

	.file-name {
		color: var(--text-primary);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		flex: 1;
	}

	.file-name-btn {
		background: none;
		border: none;
		color: var(--text-primary);
		cursor: pointer;
		padding: 0;
		flex: 1;
		text-align: left;
		font-size: 13px;
		transition: color 0.2s;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.file-name-btn:hover {
		color: var(--accent);
	}

	.file-name-btn.selected {
		color: var(--accent);
		font-weight: 500;
	}
</style>
