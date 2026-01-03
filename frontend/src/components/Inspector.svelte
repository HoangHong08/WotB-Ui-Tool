<script>
	import { onMount } from 'svelte';
	import { ParseYAML } from '../../wailsjs/go/main/App.js';

	export let selectedFile = null;
	export let fileContent = '';
	export let currentFileType = '';

	let yamlStructure = null;
	let parseError = '';

	$: if (fileContent && currentFileType === 'yaml') {
		parseYAMLStructure(fileContent);
	}

	async function parseYAMLStructure(content) {
		try {
			const pkg = await ParseYAML(content);
			yamlStructure = pkg;
			parseError = '';
		} catch (err) {
			console.error('Failed to parse YAML:', err);
			parseError = String(err);
			yamlStructure = null;
		}
	}

	function formatValue(value) {
		if (Array.isArray(value)) {
			return `[${value.join(', ')}]`;
		}
		if (typeof value === 'object') {
			return JSON.stringify(value);
		}
		return String(value);
	}

	function renderYAMLStructure(obj, depth = 0) {
		if (!obj) return [];

		const items = [];

		// Essential properties (Priority 1)
		const essentialProps = ['class', 'name', 'customClass', 'visible', 'input'];
		for (const prop of essentialProps) {
			if (prop in obj) {
				items.push({
					type: 'scalar',
					key: prop,
					value: obj[prop],
					depth,
				});
			}
		}

		// Layout properties
		if (obj.size) {
			items.push({
				type: 'scalar',
				key: 'size',
				value: Array.isArray(obj.size) ? `[${obj.size.join(', ')}]` : formatValue(obj.size),
				depth,
			});
		}

		if (obj.position) {
			items.push({
				type: 'scalar',
				key: 'position',
				value: Array.isArray(obj.position) ? `[${obj.position.join(', ')}]` : formatValue(obj.position),
				depth,
			});
		}

		if (obj.pivot) {
			items.push({
				type: 'scalar',
				key: 'pivot',
				value: Array.isArray(obj.pivot) ? `[${obj.pivot.join(', ')}]` : formatValue(obj.pivot),
				depth,
			});
		}

		// Additional properties
		const additionalProps = ['alpha', 'enabled', 'className'];
		for (const prop of additionalProps) {
			if (prop in obj) {
				items.push({
					type: 'scalar',
					key: prop,
					value: obj[prop],
					depth,
				});
			}
		}

		// CSS classes
		if (obj.classes) {
			items.push({
				type: 'scalar',
				key: 'classes',
				value: obj.classes,
				depth,
			});
		}

		// Legacy rect property
		if (obj.rect && !obj.size && !obj.position) {
			items.push({
				type: 'section',
				title: 'Rect',
				depth,
			});
			items.push({
				type: 'scalar',
				key: 'rect',
				value: `[${obj.rect.x}, ${obj.rect.y}, ${obj.rect.width}, ${obj.rect.height}]`,
				depth: depth + 1,
			});
		}

		// Components section
		if (obj.components && Object.keys(obj.components).length > 0) {
			items.push({
				type: 'section',
				title: `Components (${Object.keys(obj.components).length})`,
				depth,
			});

			for (const [compName, compProps] of Object.entries(obj.components)) {
				items.push({
					type: 'component-header',
					name: compName,
					depth: depth + 1,
				});

				if (typeof compProps === 'object' && compProps !== null && Object.keys(compProps).length > 0) {
					for (const [propKey, propValue] of Object.entries(compProps)) {
						items.push({
							type: 'scalar',
							key: propKey,
							value: formatValue(propValue),
							depth: depth + 2,
						});
					}
				}
			}
		}

		// Children (recursive)
		if (obj.children && Array.isArray(obj.children) && obj.children.length > 0) {
			items.push({
				type: 'section',
				title: `Children (${obj.children.length})`,
				depth,
			});

			for (const child of obj.children) {
				if (typeof child === 'object' && child !== null) {
					const childName = child.name || child.class || 'Unknown';
					const childClass = child.class || 'UIControl';
					items.push({
						type: 'child-header',
						name: childName,
						class: childClass,
						depth: depth + 1,
					});

					// Recursively add child properties
					const childItems = renderYAMLStructure(child, depth + 2);
					items.push(...childItems);
				}
			}
		}

		return items;
	}
</script>

<div class="inspector">
	<div class="inspector-header">
		<span class="inspector-title">Inspector</span>
	</div>

	<div class="inspector-content">
		{#if !selectedFile}
			<div class="empty-state">
				<p>Select a file to view details</p>
			</div>
		{:else if currentFileType === 'yaml'}
			{#if parseError}
				<div class="error-message">
					<strong>Parse Error:</strong>
					<pre>{parseError}</pre>
				</div>
			{:else if yamlStructure}
				<div class="structure-tree">
					{#each renderYAMLStructure(yamlStructure) as item (item.key || item.title || item.name)}
						{#if item.type === 'section'}
							<div class="section-header" style="padding-left: {item.depth * 12}px">
								{item.title}
							</div>
						{:else if item.type === 'scalar'}
							<div class="property" style="padding-left: {item.depth * 12}px">
								<span class="prop-key">{item.key}</span>
								<span class="prop-value">{formatValue(item.value)}</span>
							</div>
						{:else if item.type === 'component-header'}
							<div class="component-header" style="padding-left: {item.depth * 12}px">
								<span class="comp-icon">⚙️</span>
								<span class="comp-name">{item.name}</span>
							</div>
						{:else if item.type === 'child-header'}
							<div class="child-header" style="padding-left: {item.depth * 12}px">
								<span class="child-icon">📦</span>
								<span class="child-name">{item.name}</span>
								<span class="child-class">{item.class}</span>
							</div>
						{/if}
					{/each}
				</div>
			{:else}
				<div class="empty-state">
					<p>No YAML structure to display</p>
				</div>
			{/if}
		{:else if currentFileType === 'webp'}
			<div class="image-preview">
				<p>WebP Preview</p>
				<img src={selectedFile.path} alt={selectedFile.name} />
			</div>
		{:else}
			<div class="empty-state">
				<p>
					No inspector available for {currentFileType} files
				</p>
			</div>
		{/if}
	</div>
</div>

<style>
	.inspector {
		display: flex;
		flex-direction: column;
		height: 100%;
		background-color: var(--bg-secondary);
	}

	.inspector-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 8px 12px;
		border-bottom: 1px solid var(--border);
		background-color: var(--bg-tertiary);
		height: 35px;
	}

	.inspector-title {
		font-weight: 500;
		font-size: 12px;
		color: var(--text-primary);
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}

	.inspector-content {
		flex: 1;
		overflow-y: auto;
		padding: 8px;
	}

	.empty-state {
		display: flex;
		align-items: center;
		justify-content: center;
		height: 100%;
		color: var(--text-secondary);
		text-align: center;
		padding: 20px;
	}

	.empty-state p {
		margin: 0;
		font-size: 12px;
	}

	.error-message {
		padding: 8px;
		background-color: var(--bg-tertiary);
		border-left: 3px solid #f44747;
		border-radius: 3px;
		font-size: 12px;
		color: #f44747;
		margin-bottom: 8px;
	}

	.error-message pre {
		margin: 4px 0 0 0;
		overflow-x: auto;
		font-size: 11px;
		background-color: var(--bg-primary);
		padding: 4px;
		border-radius: 2px;
	}

	.structure-tree {
		font-size: 12px;
		font-family: 'Fira Code', monospace;
	}

	.section-header {
		color: var(--accent);
		font-weight: 600;
		margin-top: 8px;
		margin-bottom: 4px;
		padding: 4px 0;
		border-bottom: 1px solid var(--border);
	}

	.component-header {
		color: #9cdcfe;
		font-weight: 600;
		margin-top: 6px;
		margin-bottom: 2px;
		padding: 3px 0;
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.comp-icon {
		font-size: 14px;
	}

	.comp-name {
		font-family: 'Fira Code', monospace;
		font-size: 12px;
	}

	.child-header {
		color: #ce9178;
		font-weight: 600;
		margin-top: 6px;
		margin-bottom: 2px;
		padding: 3px 0;
		display: flex;
		align-items: center;
		gap: 6px;
		border-left: 3px solid #ce9178;
		padding-left: 9px !important;
	}

	.child-icon {
		font-size: 14px;
	}

	.child-name {
		font-family: 'Fira Code', monospace;
		font-size: 12px;
		font-weight: 600;
	}

	.child-class {
		font-size: 11px;
		color: var(--text-secondary);
		margin-left: 8px;
	}

	.property {
		display: flex;
		justify-content: space-between;
		padding: 2px 0;
		color: var(--text-primary);
	}

	.prop-key {
		color: var(--accent);
		margin-right: 8px;
		font-weight: 500;
	}

	.prop-value {
		color: var(--text-secondary);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		word-break: break-all;
		max-width: 150px;
	}

	.image-preview {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		height: 100%;
		gap: 8px;
		color: var(--text-secondary);
	}

	.image-preview img {
		max-width: 100%;
		max-height: 300px;
		border-radius: 3px;
		border: 1px solid var(--border);
	}
</style>
