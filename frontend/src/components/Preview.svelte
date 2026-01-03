<script>
	import { onMount } from 'svelte';
	import { ReadWebPWithFrames, GetFrameHighlight, GetAnimationSequence, ValidateYAML, ValidateAssets, ValidateComprehensive } from '../../wailsjs/go/main/App.js';

	export let selectedFile = null;
	export let currentFileType = '';

	// State
	let webpFrame = null;
	let selectedFrameName = null;
	let selectedFrameHighlight = null;
	let animationSequence = null;
	let isAnimating = false;
	let currentAnimationFrame = 0;
	let frameRate = 12;

	// UI state
	let viewMode = 'list'; // 'list', 'gallery', 'animation'
	let webpImage = null;
	let error = '';

	// Validation state
	let validationResult = null;
	let isValidating = false;
	let validationMode = 'comprehensive'; // 'yaml', 'assets', 'comprehensive'
	let showValidationPanel = false;

	$: if (selectedFile && currentFileType === 'webp') {
		loadWebPWithFrames();
	}

	$: if (selectedFile && (currentFileType === 'yaml' || currentFileType === 'yml')) {
		validateFile(validationMode);
	}

	async function loadWebPWithFrames() {
		try {
			error = '';
			webpFrame = await ReadWebPWithFrames(selectedFile.path);

			if (webpFrame && webpFrame.metadata && webpFrame.metadata.frameList.length > 0) {
				// Select first frame by default
				selectedFrameName = webpFrame.metadata.frameList[0].name;
				loadFrameHighlight(selectedFrameName);

				// Load image data
				if (webpFrame.webpBase64) {
					webpImage = `data:image/webp;base64,${webpFrame.webpBase64}`;
				}

				// Try to load animation sequence (assume frames are named "frameX")
				loadAnimationSequence('frame');
			}
		} catch (err) {
			console.error('Failed to load WebP with frames:', err);
			error = String(err);
			webpFrame = null;
		}
	}

	async function loadFrameHighlight(frameName) {
		if (!selectedFile) return;

		try {
			selectedFrameHighlight = await GetFrameHighlight(selectedFile.path, frameName);
			selectedFrameName = frameName;
		} catch (err) {
			console.error('Failed to get frame highlight:', err);
			selectedFrameHighlight = null;
		}
	}

	async function loadAnimationSequence(prefix) {
		if (!selectedFile) return;

		try {
			animationSequence = await GetAnimationSequence(selectedFile.path, prefix);
		} catch (err) {
			// Animation sequence not found for this prefix - that's okay
			animationSequence = null;
		}
	}

	function selectFrame(frameName) {
		loadFrameHighlight(frameName);
	}

	function startAnimation() {
		if (!animationSequence || animationSequence.frameNames.length === 0) {
			return;
		}

		isAnimating = true;
		currentAnimationFrame = 0;
		frameRate = animationSequence.frameRate || 12;
		playNextFrame();
	}

	function stopAnimation() {
		isAnimating = false;
		currentAnimationFrame = 0;
	}

	function playNextFrame() {
		if (!isAnimating || !animationSequence) {
			return;
		}

		const frameName = animationSequence.frameNames[currentAnimationFrame];
		selectFrame(frameName);

		currentAnimationFrame = (currentAnimationFrame + 1) % animationSequence.frameNames.length;

		// Schedule next frame based on frame rate
		const delayMs = 1000 / frameRate;
		setTimeout(playNextFrame, delayMs);
	}

	function downloadFrame() {
		if (!selectedFrameHighlight || !webpImage) return;

		// Create canvas to extract and save frame
		const canvas = document.createElement('canvas');
		canvas.width = selectedFrameHighlight.width;
		canvas.height = selectedFrameHighlight.height;

		const ctx = canvas.getContext('2d');
		const img = new Image();

		img.onload = () => {
			ctx.drawImage(
				img,
				selectedFrameHighlight.x,
				selectedFrameHighlight.y,
				selectedFrameHighlight.width,
				selectedFrameHighlight.height,
				0,
				0,
				selectedFrameHighlight.width,
				selectedFrameHighlight.height
			);

			canvas.toBlob((blob) => {
				const url = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = url;
				a.download = `${selectedFrameName}.png`;
				a.click();
				URL.revokeObjectURL(url);
			});
		};

		img.src = webpImage;
	}

	function getThumbnailCanvas(frame) {
		return null; // Canvas reference for frame extraction
	}

	// Validation functions
	async function validateFile(mode) {
		if (!selectedFile) return;

		isValidating = true;
		validationResult = null;

		try {
			let result;
			switch (mode) {
				case 'yaml':
					result = await ValidateYAML(selectedFile.path);
					break;
				case 'assets':
					result = await ValidateAssets(selectedFile.path);
					break;
				case 'comprehensive':
				default:
					result = await ValidateComprehensive(selectedFile.path);
					break;
			}

			validationResult = result;
			showValidationPanel = true;
		} catch (err) {
			console.error('Validation failed:', err);
			validationResult = {
				valid: false,
				errors: [
					{
						severity: 'error',
						code: 'VALIDATION_ERROR',
						message: String(err),
						location: selectedFile.path,
						details: {}
					}
				],
				warnings: [],
				info: []
			};
			showValidationPanel = true;
		} finally {
			isValidating = false;
		}
	}

	function runValidation() {
		if (selectedFile && (currentFileType === 'yaml' || currentFileType === 'yml')) {
			validateFile(validationMode);
		}
	}

	function getValidationStatusColor(severity) {
		switch (severity) {
			case 'error':
				return '#f44747';
			case 'warning':
				return '#dcdcaa';
			case 'info':
				return '#4fc1ff';
			default:
				return '#cccccc';
		}
	}
</script>


<div class="preview-container">
	{#if !selectedFile}
		<div class="empty-state">
			<p>Select a file to preview</p>
		</div>
	{:else if currentFileType === 'webp'}
		<div class="webp-inspector">
			{#if error}
				<div class="error-message">
					<strong>Error:</strong>
					<pre>{error}</pre>
				</div>
			{:else if webpFrame && webpFrame.metadata}
				<!-- View Mode Tabs -->
				<div class="view-tabs">
					<button
						class={`tab ${viewMode === 'list' ? 'active' : ''}`}
						on:click={() => (viewMode = 'list')}
					>
						📋 Frame List
					</button>
					<button
						class={`tab ${viewMode === 'gallery' ? 'active' : ''}`}
						on:click={() => (viewMode = 'gallery')}
					>
						🖼️ Gallery
					</button>
					{#if animationSequence}
						<button
							class={`tab ${viewMode === 'animation' ? 'active' : ''}`}
							on:click={() => (viewMode = 'animation')}
						>
							▶️ Animation
						</button>
					{/if}
				</div>

				<div class="inspector-content">
					<!-- Frame List View -->
					{#if viewMode === 'list'}
						<div class="list-view">
							<div class="frame-selector">
								<h3>Frames ({webpFrame.metadata.frameList.length})</h3>
								<div class="frame-list">
									{#each webpFrame.metadata.frameList as frame}
										<button
											class={`frame-item ${selectedFrameName === frame.name ? 'selected' : ''}`}
											on:click={() => selectFrame(frame.name)}
										>
											<span class="frame-name">{frame.name}</span>
											<span class="frame-dims">{frame.width}×{frame.height}</span>
										</button>
									{/each}
								</div>
							</div>

							<div class="preview-section">
								{#if webpImage && selectedFrameHighlight}
									<div class="image-container">
										<img src={webpImage} alt="WebP Preview" />
										<!-- SVG overlay for frame highlighting -->
										<svg class="frame-overlay" viewBox="0 0 800 600">
											<rect
												x={selectedFrameHighlight.x}
												y={selectedFrameHighlight.y}
												width={selectedFrameHighlight.width}
												height={selectedFrameHighlight.height}
												class="frame-highlight"
											/>
										</svg>
									</div>

									<div class="frame-info">
										<p><strong>Frame:</strong> {selectedFrameName}</p>
										<p><strong>Position:</strong> ({selectedFrameHighlight.x}, {selectedFrameHighlight.y})</p>
										<p><strong>Size:</strong> {selectedFrameHighlight.width}×{selectedFrameHighlight.height}</p>
										<button class="download-btn" on:click={downloadFrame}>
											⬇️ Export Frame
										</button>
									</div>
								{/if}
							</div>
						</div>
					{/if}

					<!-- Gallery View -->
					{#if viewMode === 'gallery'}
						<div class="gallery-view">
							<h3>Frame Gallery</h3>
							<div class="thumbnail-grid">
								{#each webpFrame.metadata.frameList as frame}
									<div
										class={`thumbnail ${selectedFrameName === frame.name ? 'selected' : ''}`}
										on:click={() => selectFrame(frame.name)}
										role="button"
										tabindex="0"
									>
										{#if webpImage && selectedFrameHighlight && selectedFrameName === frame.name}
											<div class="thumb-canvas-wrapper">
												<canvas
													bind:this={getThumbnailCanvas(frame)}
													width={frame.width}
													height={frame.height}
												/>
											</div>
										{:else}
											<div class="thumb-placeholder">
												{frame.name}
											</div>
										{/if}
										<div class="thumb-label">{frame.name}</div>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- Animation View -->
					{#if viewMode === 'animation' && animationSequence}
						<div class="animation-view">
							<h3>Animation Preview: {animationSequence.name}</h3>

							{#if webpImage && selectedFrameHighlight}
								<div class="animation-preview">
									<div class="image-container">
										<img src={webpImage} alt="Animation Frame" />
										<svg class="frame-overlay" viewBox="0 0 800 600">
											<rect
												x={selectedFrameHighlight.x}
												y={selectedFrameHighlight.y}
												width={selectedFrameHighlight.width}
												height={selectedFrameHighlight.height}
												class="frame-highlight"
											/>
										</svg>
									</div>

									<div class="animation-controls">
										<button
											class={`control-btn ${isAnimating ? 'stop' : 'play'}`}
											on:click={() => (isAnimating ? stopAnimation() : startAnimation())}
										>
											{isAnimating ? '⏹️ Stop' : '▶️ Play'}
										</button>

										<div class="frame-counter">
											Frame {currentAnimationFrame + 1} / {animationSequence.frameNames.length}
										</div>

										<div class="fps-control">
											<label>FPS:</label>
											<input type="number" bind:value={frameRate} min="1" max="60" />
										</div>

										<div class="frame-display">
											<strong>Current:</strong> {animationSequence.frameNames[currentAnimationFrame]}
										</div>
									</div>
								</div>
							{/if}

							<!-- Keyframes list -->
							<div class="keyframes-list">
								<h4>Keyframes</h4>
								<div class="keyframes">
									{#each animationSequence.frameNames as frameName, idx}
										<button
											class={`keyframe ${idx === currentAnimationFrame && isAnimating ? 'playing' : ''}`}
											on:click={() => {
												currentAnimationFrame = idx;
												selectFrame(frameName);
											}}
										>
											{idx}
										</button>
									{/each}
								</div>
							</div>
						</div>
					{/if}
				</div>
			{:else}
				<div class="loading-state">
					<p>Loading WebP frames...</p>
				</div>
			{/if}
		</div>
	{:else if currentFileType === 'yaml' || currentFileType === 'yml'}
		<div class="validation-inspector">
			<!-- Validation Controls -->
			<div class="validation-controls">
				<div class="control-group">
					<label for="validation-mode">Validation Mode:</label>
					<select id="validation-mode" bind:value={validationMode} on:change={runValidation}>
						<option value="comprehensive">Comprehensive</option>
						<option value="yaml">YAML Syntax</option>
						<option value="assets">Asset References</option>
					</select>
				</div>
				<button class="validate-btn" on:click={runValidation} disabled={isValidating}>
					{isValidating ? '⏳ Validating...' : '🔍 Validate'}
				</button>
			</div>

			<!-- Validation Results -->
			{#if validationResult}
				<div class={`validation-result ${validationResult.valid ? 'valid' : 'invalid'}`}>
					<div class="result-header">
						<span class="result-status">
							{validationResult.valid ? '✓ Valid' : '✗ Invalid'}
						</span>
						<span class="result-summary">
							{validationResult.errors.length} errors,
							{validationResult.warnings.length} warnings,
							{validationResult.info.length} info
						</span>
					</div>

					<!-- Errors -->
					{#if validationResult.errors.length > 0}
						<div class="validation-section error-section">
							<h4>🔴 Errors ({validationResult.errors.length})</h4>
							<div class="error-list">
								{#each validationResult.errors as err (err.code + err.location)}
									<div class="validation-item error">
										<div class="item-header">
											<span class="item-code">{err.code}</span>
											<span class="item-location">{err.location}</span>
										</div>
										<div class="item-message">{err.message}</div>
										{#if err.details && Object.keys(err.details).length > 0}
											<div class="item-details">
												{#each Object.entries(err.details) as [key, value]}
													<div class="detail-line">
														<strong>{key}:</strong> {JSON.stringify(value)}
													</div>
												{/each}
											</div>
										{/if}
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- Warnings -->
					{#if validationResult.warnings.length > 0}
						<div class="validation-section warning-section">
							<h4>🟡 Warnings ({validationResult.warnings.length})</h4>
							<div class="warning-list">
								{#each validationResult.warnings as warn (warn.code + warn.location)}
									<div class="validation-item warning">
										<div class="item-header">
											<span class="item-code">{warn.code}</span>
											<span class="item-location">{warn.location}</span>
										</div>
										<div class="item-message">{warn.message}</div>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- Info -->
					{#if validationResult.info.length > 0}
						<div class="validation-section info-section">
							<h4>ℹ️ Info ({validationResult.info.length})</h4>
							<div class="info-list">
								{#each validationResult.info as inf (inf.code + inf.location)}
									<div class="validation-item info">
										<div class="item-header">
											<span class="item-code">{inf.code}</span>
										</div>
										<div class="item-message">{inf.message}</div>
									</div>
								{/each}
							</div>
						</div>
					{/if}
				</div>
			{:else}
				<div class="empty-state">
					<p>Click "Validate" to check file syntax and integrity</p>
				</div>
			{/if}
		</div>
	{:else}
		<div class="empty-state">
			<p>No preview available for {currentFileType} files</p>
		</div>
	{/if}
</div>

<style>
	.preview-container {
		display: flex;
		flex-direction: column;
		height: 100%;
		width: 100%;
		background-color: var(--bg-primary);
	}

	.empty-state,
	.loading-state {
		display: flex;
		align-items: center;
		justify-content: center;
		height: 100%;
		color: var(--text-secondary);
		text-align: center;
		padding: 20px;
	}

	.webp-inspector {
		display: flex;
		flex-direction: column;
		height: 100%;
		width: 100%;
	}

	/* View Mode Tabs */
	.view-tabs {
		display: flex;
		gap: 8px;
		padding: 8px 12px;
		background-color: var(--bg-secondary);
		border-bottom: 1px solid var(--border);
		flex-wrap: wrap;
	}

	.tab {
		padding: 6px 12px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		color: var(--text-primary);
		cursor: pointer;
		border-radius: 3px;
		font-size: 12px;
		transition: all 0.2s ease;
	}

	.tab:hover {
		background-color: var(--bg-secondary);
	}

	.tab.active {
		background-color: var(--accent);
		color: white;
		border-color: var(--accent);
	}

	/* Inspector Content */
	.inspector-content {
		flex: 1;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
	}

	/* Error Message */
	.error-message {
		padding: 12px;
		background-color: var(--bg-tertiary);
		border-left: 3px solid #f44747;
		color: #f44747;
		margin: 8px;
		border-radius: 3px;
	}

	.error-message pre {
		margin: 4px 0 0 0;
		font-size: 11px;
		background-color: var(--bg-primary);
		padding: 4px;
		border-radius: 2px;
		overflow-x: auto;
	}

	/* List View */
	.list-view {
		display: grid;
		grid-template-columns: 250px 1fr;
		gap: 12px;
		padding: 12px;
		height: 100%;
	}

	.frame-selector {
		display: flex;
		flex-direction: column;
		gap: 8px;
		border-right: 1px solid var(--border);
		padding-right: 12px;
		overflow-y: auto;
	}

	.frame-selector h3 {
		font-size: 12px;
		margin: 0;
		color: var(--text-primary);
		text-transform: uppercase;
		font-weight: 600;
	}

	.frame-list {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.frame-item {
		padding: 8px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		color: var(--text-primary);
		cursor: pointer;
		border-radius: 3px;
		font-size: 11px;
		display: flex;
		justify-content: space-between;
		align-items: center;
		transition: all 0.2s ease;
	}

	.frame-item:hover {
		background-color: var(--bg-secondary);
	}

	.frame-item.selected {
		background-color: var(--accent);
		color: white;
		border-color: var(--accent);
	}

	.frame-name {
		font-weight: 500;
	}

	.frame-dims {
		font-size: 10px;
		opacity: 0.8;
	}

	.preview-section {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.image-container {
		position: relative;
		flex: 1;
		min-height: 200px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		border-radius: 3px;
		overflow: hidden;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.image-container img {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
	}

	.frame-overlay {
		position: absolute;
		top: 0;
		left: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
	}

	.frame-highlight {
		fill: none;
		stroke: #00ff00;
		stroke-width: 2;
		stroke-dasharray: 4, 4;
		opacity: 0.8;
	}

	.frame-info {
		padding: 8px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		border-radius: 3px;
		font-size: 11px;
		color: var(--text-primary);
	}

	.frame-info p {
		margin: 4px 0;
	}

	.download-btn {
		margin-top: 8px;
		padding: 6px 12px;
		background-color: var(--accent);
		color: white;
		border: none;
		border-radius: 3px;
		cursor: pointer;
		font-size: 11px;
		transition: opacity 0.2s ease;
	}

	.download-btn:hover {
		opacity: 0.8;
	}

	/* Gallery View */
	.gallery-view {
		padding: 12px;
		overflow-y: auto;
		flex: 1;
	}

	.gallery-view h3 {
		font-size: 12px;
		margin: 0 0 12px 0;
		color: var(--text-primary);
		text-transform: uppercase;
		font-weight: 600;
	}

	.thumbnail-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
		gap: 8px;
	}

	.thumbnail {
		aspect-ratio: 1;
		background-color: var(--bg-tertiary);
		border: 2px solid var(--border);
		border-radius: 3px;
		cursor: pointer;
		transition: all 0.2s ease;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}

	.thumbnail:hover {
		border-color: var(--accent);
		box-shadow: 0 0 8px rgba(0, 122, 204, 0.3);
	}

	.thumbnail.selected {
		border-color: var(--accent);
		background-color: var(--accent);
		box-shadow: 0 0 12px rgba(0, 122, 204, 0.5);
	}

	.thumb-canvas-wrapper {
		width: 100%;
		height: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.thumb-canvas-wrapper canvas {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
	}

	.thumb-placeholder {
		font-size: 9px;
		text-align: center;
		color: var(--text-secondary);
		padding: 4px;
	}

	.thumb-label {
		font-size: 9px;
		color: var(--text-primary);
		margin-top: 4px;
		text-align: center;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		width: 100%;
	}

	/* Animation View */
	.animation-view {
		padding: 12px;
		overflow-y: auto;
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.animation-view h3 {
		font-size: 12px;
		margin: 0;
		color: var(--text-primary);
		text-transform: uppercase;
		font-weight: 600;
	}

	.animation-preview {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.animation-preview .image-container {
		height: 300px;
		flex: none;
	}

	.animation-controls {
		display: flex;
		gap: 12px;
		align-items: center;
		padding: 8px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		border-radius: 3px;
		flex-wrap: wrap;
	}

	.control-btn {
		padding: 6px 12px;
		background-color: var(--accent);
		color: white;
		border: none;
		border-radius: 3px;
		cursor: pointer;
		font-size: 12px;
		transition: opacity 0.2s ease;
	}

	.control-btn:hover {
		opacity: 0.8;
	}

	.control-btn.stop {
		background-color: #d32f2f;
	}

	.frame-counter {
		font-size: 11px;
		color: var(--text-secondary);
		font-weight: 500;
	}

	.fps-control {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 11px;
		color: var(--text-primary);
	}

	.fps-control input {
		width: 50px;
		padding: 4px;
		border: 1px solid var(--border);
		background-color: var(--bg-primary);
		color: var(--text-primary);
		border-radius: 2px;
		font-size: 11px;
	}

	.frame-display {
		font-size: 11px;
		color: var(--text-primary);
		font-family: 'Fira Code', monospace;
	}

	.keyframes-list {
		flex: 1;
		overflow-y: auto;
		padding: 8px;
		background-color: var(--bg-tertiary);
		border: 1px solid var(--border);
		border-radius: 3px;
	}

	.keyframes-list h4 {
		font-size: 11px;
		margin: 0 0 8px 0;
		color: var(--text-primary);
		text-transform: uppercase;
		font-weight: 600;
	}

	.keyframes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(35px, 1fr));
		gap: 4px;
	}

	.keyframe {
		padding: 4px 6px;
		background-color: var(--bg-secondary);
		border: 1px solid var(--border);
		color: var(--text-primary);
		cursor: pointer;
		border-radius: 2px;
		font-size: 10px;
		font-weight: 500;
		transition: all 0.2s ease;
	}

	.keyframe:hover {
		background-color: var(--bg-primary);
		border-color: var(--accent);
	}

	.keyframe.playing {
		background-color: var(--accent);
		color: white;
		border-color: var(--accent);
	}

	/* Validation Inspector Styles */
	.validation-inspector {
		display: flex;
		flex-direction: column;
		height: 100%;
		padding: 12px;
		gap: 12px;
	}

	.validation-controls {
		display: flex;
		gap: 12px;
		align-items: center;
		flex-wrap: wrap;
		padding: 12px;
		background-color: var(--bg-secondary);
		border: 1px solid var(--border);
		border-radius: 3px;
	}

	.control-group {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 12px;
		color: var(--text-primary);
	}

	.control-group label {
		font-weight: 500;
	}

	.control-group select {
		padding: 6px 8px;
		background-color: var(--bg-primary);
		border: 1px solid var(--border);
		color: var(--text-primary);
		border-radius: 3px;
		font-size: 12px;
	}

	.validate-btn {
		padding: 6px 16px;
		background-color: var(--accent);
		color: white;
		border: none;
		border-radius: 3px;
		cursor: pointer;
		font-size: 12px;
		font-weight: 500;
		transition: opacity 0.2s ease;
	}

	.validate-btn:hover:not(:disabled) {
		opacity: 0.8;
	}

	.validate-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.validation-result {
		flex: 1;
		overflow-y: auto;
		padding: 12px;
		background-color: var(--bg-secondary);
		border: 1px solid var(--border);
		border-radius: 3px;
		border-left: 4px solid var(--border);
	}

	.validation-result.valid {
		border-left-color: #4ec9b0;
	}

	.validation-result.invalid {
		border-left-color: #f44747;
	}

	.result-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 12px;
		padding-bottom: 8px;
		border-bottom: 1px solid var(--border);
	}

	.result-status {
		font-weight: 600;
		font-size: 13px;
		color: var(--text-primary);
	}

	.result-summary {
		font-size: 11px;
		color: var(--text-secondary);
	}

	.validation-section {
		margin-bottom: 12px;
	}

	.validation-section h4 {
		font-size: 11px;
		margin: 0 0 8px 0;
		color: var(--text-primary);
		text-transform: uppercase;
		font-weight: 600;
	}

	.error-section h4 {
		color: #f44747;
	}

	.warning-section h4 {
		color: #dcdcaa;
	}

	.info-section h4 {
		color: #4fc1ff;
	}

	.error-list,
	.warning-list,
	.info-list {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.validation-item {
		padding: 8px;
		background-color: var(--bg-tertiary);
		border-left: 3px solid var(--border);
		border-radius: 2px;
		font-size: 11px;
	}

	.validation-item.error {
		border-left-color: #f44747;
	}

	.validation-item.warning {
		border-left-color: #dcdcaa;
	}

	.validation-item.info {
		border-left-color: #4fc1ff;
	}

	.item-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 4px;
	}

	.item-code {
		font-weight: 600;
		font-family: 'Fira Code', monospace;
		color: var(--accent);
	}

	.item-location {
		font-size: 10px;
		color: var(--text-secondary);
		font-family: 'Fira Code', monospace;
	}

	.item-message {
		color: var(--text-primary);
		margin-bottom: 4px;
	}

	.item-details {
		margin-top: 4px;
		padding: 4px 0 0 8px;
		border-left: 1px solid var(--border);
		padding-left: 8px;
	}

	.detail-line {
		font-size: 10px;
		color: var(--text-secondary);
		font-family: 'Fira Code', monospace;
		margin: 2px 0;
	}
</style>
