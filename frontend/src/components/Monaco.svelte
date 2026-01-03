<script>
	import { onMount } from 'svelte';
	import { createEventDispatcher } from 'svelte';

	export let fileContent = '';
	export let language = 'yaml';

	const dispatch = createEventDispatcher();

	let editor;
	let monacoEditor = null;

	onMount(async () => {
		// Dynamically load Monaco Editor
		const { loader } = await import('monaco-editor');

		loader.config({ paths: { vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.50.0/min/vs' } });

		const monaco = await new Promise((resolve) => {
			loader.require(['vs/editor/editor.main'], () => {
				resolve(window.monaco);
			});
		});

		// Create editor instance
		monacoEditor = monaco.editor.create(editor, {
			value: fileContent,
			language: language,
			theme: 'vs-dark',
			fontFamily: "'Fira Code', 'Courier New', monospace",
			fontSize: 13,
			tabSize: 2,
			insertSpaces: true,
			wordWrap: 'on',
			minimap: { enabled: true },
			automaticLayout: true,
		});

		// Listen for changes
		monacoEditor.onDidChangeModelContent(() => {
			const content = monacoEditor.getValue();
			dispatch('change', content);
		});

		// Listen for save shortcut (Ctrl+S / Cmd+S)
		monacoEditor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS, () => {
			dispatch('save');
		});
	});

	// Update editor content when prop changes
	$: if (monacoEditor && fileContent) {
		const currentValue = monacoEditor.getValue();
		if (currentValue !== fileContent) {
			monacoEditor.setValue(fileContent);
		}
	}

	// Update language when it changes
	$: if (monacoEditor && language) {
		const model = monacoEditor.getModel();
		if (model) {
			window.monaco.editor.setModelLanguage(model, language);
		}
	}
</script>

<div class="editor-container" bind:this={editor} />

<style>
	.editor-container {
		width: 100%;
		height: 100%;
		overflow: hidden;
	}

	:global(.monaco-editor) {
		background-color: #1e1e1e;
		color: #e0e0e0;
	}

	:global(.vs-dark .monaco-editor-background) {
		background-color: #1e1e1e;
	}

	:global(.vs-dark .line-numbers) {
		color: #858585;
	}

	:global(.vs-dark .current-line-number) {
		color: #e0e0e0;
	}

	:global(.vs-dark.vs-dark .monaco-editor .lines-content) {
		background-color: #1e1e1e;
	}
</style>
