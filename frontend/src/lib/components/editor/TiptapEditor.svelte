<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { 
		Bold, 
		Italic, 
		Underline as UnderlineIcon, 
		Strikethrough, 
		Code, 
		Heading1, 
		Heading2, 
		Heading3, 
		List, 
		ListOrdered, 
		Quote, 
		Minus, 
		Image as ImageIcon, 
		Undo, 
		Redo, 
		Eraser, 
		Code2, 
		Eye,
		Pilcrow,
		Link as LinkIcon
	} from 'lucide-svelte';

	let { 
		content = '', 
		placeholder = 'Ketik isi soal di sini atau beralih ke Mode HTML...', 
		onUpdate, 
		disabled = false 
	}: {
		content?: string;
		placeholder?: string;
		onUpdate?: (html: string) => void;
		disabled?: boolean;
	} = $props();

	let editorEl = $state<HTMLDivElement>();
	let editor: any = $state(null);
	let loaded = $state(false);

	// Editor states
	let isHtmlMode = $state(false);
	let rawHtml = $state('');
	let showImageDialog = $state(false);
	let imageUrlInput = $state('');

	// Active states for toolbar highlight
	let isBold = $state(false);
	let isItalic = $state(false);
	let isUnderline = $state(false);
	let isStrike = $state(false);
	let isCode = $state(false);
	let isH1 = $state(false);
	let isH2 = $state(false);
	let isH3 = $state(false);
	let isBulletList = $state(false);
	let isOrderedList = $state(false);
	let isBlockquote = $state(false);

	// Word & character stats
	let charCount = $state(0);
	let wordCount = $state(0);

	function updateActiveStates() {
		if (!editor) return;
		isBold = editor.isActive('bold');
		isItalic = editor.isActive('italic');
		isUnderline = editor.isActive('underline');
		isStrike = editor.isActive('strike');
		isCode = editor.isActive('code');
		isH1 = editor.isActive('heading', { level: 1 });
		isH2 = editor.isActive('heading', { level: 2 });
		isH3 = editor.isActive('heading', { level: 3 });
		isBulletList = editor.isActive('bulletList');
		isOrderedList = editor.isActive('orderedList');
		isBlockquote = editor.isActive('blockquote');

		const text = editor.getText();
		charCount = text.length;
		wordCount = text.trim() ? text.trim().split(/\s+/).length : 0;
	}

	onMount(() => {
		async function loadEditor() {
			const [{ Editor, Mark, Node, mergeAttributes }, { StarterKit }] = await Promise.all([
				import('@tiptap/core'),
				import('@tiptap/starter-kit')
			]);

			// Custom Underline Mark
			const Underline = Mark.create({
				name: 'underline',
				parseHTML() {
					return [
						{ tag: 'u' },
						{ style: 'text-decoration=underline' },
						{ style: 'text-decoration: underline' }
					];
				},
				renderHTML({ HTMLAttributes }) {
					return ['u', mergeAttributes(HTMLAttributes), 0];
				}
			});

			// Custom Image Node
			const CustomImage = Node.create({
				name: 'image',
				inline: true,
				group: 'inline',
				selectable: true,
				draggable: true,
				atom: true,
				addAttributes() {
					return {
						src: { default: null },
						alt: { default: '' },
						title: { default: '' }
					};
				},
				parseHTML() {
					return [{ tag: 'img[src]' }];
				},
				renderHTML({ HTMLAttributes }) {
					return ['img', mergeAttributes(HTMLAttributes)];
				}
			});

			editor = new Editor({
				element: editorEl!,
				content,
				editable: !disabled,
				extensions: [
					StarterKit.configure({
						heading: { levels: [1, 2, 3] },
						codeBlock: false
					}),
					Underline,
					CustomImage
				],
				onUpdate: ({ editor: ed }: any) => {
					const html = ed.getHTML();
					rawHtml = html;
					updateActiveStates();
					onUpdate?.(html);
				},
				onSelectionUpdate: () => {
					updateActiveStates();
				},
				onTransaction: () => {
					updateActiveStates();
				}
			});

			rawHtml = content;
			updateActiveStates();
			loaded = true;
		}

		loadEditor();
	});

	onDestroy(() => {
		if (editor) {
			editor.destroy();
		}
	});

	// Sync content from outside if changed externally and not equal
	$effect(() => {
		if (editor && content !== rawHtml && !isHtmlMode) {
			editor.commands.setContent(content);
			rawHtml = content;
			updateActiveStates();
		}
	});

	$effect(() => {
		if (editor) {
			editor.setEditable(!disabled && !isHtmlMode);
		}
	});

	function toggleHtmlMode() {
		if (isHtmlMode) {
			// Switch from HTML mode to Visual mode
			if (editor) {
				editor.commands.setContent(rawHtml);
				updateActiveStates();
			}
			isHtmlMode = false;
			onUpdate?.(rawHtml);
		} else {
			// Switch from Visual mode to HTML mode
			if (editor) {
				rawHtml = editor.getHTML();
			}
			isHtmlMode = true;
		}
	}

	function handleRawHtmlInput(e: Event) {
		const target = e.target as HTMLTextAreaElement;
		rawHtml = target.value;
		onUpdate?.(rawHtml);
		charCount = rawHtml.length;
	}

	function insertImage() {
		if (!imageUrlInput.trim()) return;
		if (editor) {
			editor.chain().focus().insertContent(`<img src="${imageUrlInput.trim()}" alt="Gambar Soal" />`).run();
		} else {
			rawHtml += `<img src="${imageUrlInput.trim()}" alt="Gambar Soal" />`;
			onUpdate?.(rawHtml);
		}
		imageUrlInput = '';
		showImageDialog = false;
	}
</script>

<div class="tiptap-editor-container border border-border rounded-2xl overflow-hidden bg-background shadow-sm transition-all focus-within:ring-2 focus-within:ring-primary/40 focus-within:border-primary">
	
	<!-- Top Toolbar -->
	<div class="editor-toolbar flex flex-wrap items-center justify-between gap-1 p-2 bg-muted/50 border-b border-border text-foreground select-none">
		
		<!-- Left: Formatting Tools -->
		<div class="flex flex-wrap items-center gap-0.5">
			
			<!-- Mode Indicator or Visual buttons -->
			{#if !isHtmlMode}
				<!-- Paragraph / Normal Text -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().setParagraph().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {(!isH1 && !isH2 && !isH3) ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Paragraf Normal">
					<Pilcrow class="h-3.5 w-3.5" />
				</button>

				<!-- Headings -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 1 }).run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH1 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 1 (H1)">
					<Heading1 class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH2 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 2 (H2)">
					<Heading2 class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH3 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 3 (H3)">
					<Heading3 class="h-3.5 w-3.5" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Bold, Italic, Underline, Strike, Code -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBold().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBold ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Tebal (Ctrl+B)">
					<Bold class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleItalic().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isItalic ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Miring (Ctrl+I)">
					<Italic class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleMark('underline').run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isUnderline ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Garis Bawah (Ctrl+U)">
					<UnderlineIcon class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleStrike().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isStrike ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Coret (Strikethrough)">
					<Strikethrough class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleCode().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isCode ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Kode Inline">
					<Code class="h-3.5 w-3.5" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Lists & Blocks -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBulletList().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBulletList ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Daftar Poin (Bullet List)">
					<List class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleOrderedList().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isOrderedList ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Daftar Nomor (Numbered List)">
					<ListOrdered class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBlockquote().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBlockquote ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Kutipan (Blockquote)">
					<Quote class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().setHorizontalRule().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Garis Pembatas (Divider)">
					<Minus class="h-3.5 w-3.5" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Image Button -->
				<button 
					type="button" 
					onclick={() => showImageDialog = !showImageDialog}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Sisipkan Gambar (URL)">
					<ImageIcon class="h-3.5 w-3.5" />
				</button>

				<!-- Clear Formatting -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().unsetAllMarks().clearNodes().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-rose-500 transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Hapus Pemformatan">
					<Eraser class="h-3.5 w-3.5" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Undo & Redo -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().undo().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Undo (Ctrl+Z)">
					<Undo class="h-3.5 w-3.5" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().redo().run()}
					disabled={disabled}
					class="p-1.5 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Redo (Ctrl+Y)">
					<Redo class="h-3.5 w-3.5" />
				</button>
			{:else}
				<!-- HTML Mode Active Banner -->
				<div class="flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 text-xs font-mono font-medium">
					<Code2 class="h-3.5 w-3.5" />
					<span>Mode Editor Source HTML Aktif — Edit kode HTML langsung</span>
				</div>
			{/if}

		</div>

		<!-- Right: HTML Toggle Mode Button -->
		<div class="flex items-center gap-1 shrink-0">
			<button 
				type="button" 
				onclick={toggleHtmlMode}
				class="flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer border
					{isHtmlMode 
						? 'bg-primary text-primary-foreground border-primary shadow-sm' 
						: 'bg-background hover:bg-muted text-foreground border-border'}"
				title={isHtmlMode ? "Beralih ke Editor Visual" : "Beralih ke Editor HTML Source"}>
				{#if isHtmlMode}
					<Eye class="h-3.5 w-3.5" />
					<span>Mode Visual</span>
				{:else}
					<Code2 class="h-3.5 w-3.5" />
					<span>Mode &lt;/&gt; HTML</span>
				{/if}
			</button>
		</div>

	</div>

	<!-- Popover Insert Image -->
	{#if showImageDialog}
		<div class="p-3 bg-muted/80 border-b border-border flex items-center gap-2 animate-fade-in text-xs">
			<ImageIcon class="h-4 w-4 text-primary shrink-0" />
			<input 
				type="url" 
				bind:value={imageUrlInput}
				placeholder="Tempel tautan URL gambar (https://...)" 
				class="flex-1 px-3 py-1.5 bg-background border border-border rounded-lg text-foreground text-xs focus:outline-none focus:border-primary"
				onkeydown={(e) => { if (e.key === 'Enter') { e.preventDefault(); insertImage(); } }}
			/>
			<button 
				type="button" 
				onclick={insertImage}
				class="px-3 py-1.5 bg-primary hover:bg-primary/90 text-primary-foreground rounded-lg font-bold text-xs cursor-pointer">
				Sisipkan
			</button>
			<button 
				type="button" 
				onclick={() => { showImageDialog = false; imageUrlInput = ''; }}
				class="px-2 py-1.5 text-muted-foreground hover:text-foreground cursor-pointer">
				Batal
			</button>
		</div>
	{/if}

	<!-- Editor Viewports -->
	{#if !isHtmlMode}
		<!-- Visual TipTap Editor Surface -->
		<div 
			bind:this={editorEl} 
			class="tiptap-editor-body p-4 min-h-[160px] text-foreground text-sm cursor-text focus:outline-none">
			{#if !loaded}
				<span class="text-muted-foreground text-xs italic">{placeholder}</span>
			{/if}
		</div>
	{:else}
		<!-- Raw HTML Source Editor -->
		<div class="p-2 bg-muted/20">
			<textarea 
				value={rawHtml}
				oninput={handleRawHtmlInput}
				disabled={disabled}
				rows="8"
				placeholder="<p>Tulis atau tempel kode HTML soal di sini...</p>"
				class="w-full p-3 font-mono text-xs leading-relaxed bg-background/90 text-foreground border border-border rounded-xl focus:outline-none focus:ring-2 focus:ring-primary/40 focus:border-primary transition-all resize-y"
			></textarea>
		</div>
	{/if}

	<!-- Editor Footer Status -->
	<div class="flex items-center justify-between px-3 py-1.5 bg-muted/30 border-t border-border text-xs text-muted-foreground">
		<div class="flex items-center gap-3 font-mono">
			<span>{wordCount} kata</span>
			<span>•</span>
			<span>{charCount} karakter</span>
		</div>
		<div class="flex items-center gap-1.5">
			<span class="w-1.5 h-1.5 rounded-full {isHtmlMode ? 'bg-amber-500' : 'bg-emerald-500'}"></span>
			<span class="uppercase tracking-wider font-semibold text-xs">{isHtmlMode ? 'HTML Source' : 'Visual WYSIWYG'}</span>
		</div>
	</div>

</div>

<style>
	/* TipTap ProseMirror typography styling inside editor */
	:global(.tiptap.ProseMirror) {
		outline: none !important;
		min-height: 120px;
	}

	:global(.tiptap.ProseMirror p) {
		margin-bottom: 0.65rem;
		line-height: 1.6;
	}

	:global(.tiptap.ProseMirror p:last-child) {
		margin-bottom: 0;
	}

	:global(.tiptap.ProseMirror h1) {
		font-size: 1.4rem;
		font-weight: 800;
		margin-top: 1rem;
		margin-bottom: 0.5rem;
		line-height: 1.3;
	}

	:global(.tiptap.ProseMirror h2) {
		font-size: 1.2rem;
		font-weight: 700;
		margin-top: 0.85rem;
		margin-bottom: 0.4rem;
		line-height: 1.35;
	}

	:global(.tiptap.ProseMirror h3) {
		font-size: 1.05rem;
		font-weight: 600;
		margin-top: 0.75rem;
		margin-bottom: 0.35rem;
		line-height: 1.4;
	}

	:global(.tiptap.ProseMirror ul) {
		list-style-type: disc !important;
		padding-left: 1.5rem !important;
		margin: 0.5rem 0 !important;
	}

	:global(.tiptap.ProseMirror ol) {
		list-style-type: decimal !important;
		padding-left: 1.5rem !important;
		margin: 0.5rem 0 !important;
	}

	:global(.tiptap.ProseMirror li) {
		margin-bottom: 0.25rem !important;
		display: list-item !important;
	}

	:global(.tiptap.ProseMirror blockquote) {
		border-left: 3px solid var(--primary);
		padding-left: 0.85rem;
		margin: 0.65rem 0;
		font-style: italic;
		color: var(--muted-foreground);
	}

	:global(.tiptap.ProseMirror code) {
		background-color: var(--muted);
		padding: 0.15rem 0.35rem;
		border-radius: 0.25rem;
		font-family: monospace;
		font-size: 0.85em;
		border: 1px solid var(--border);
	}

	:global(.tiptap.ProseMirror hr) {
		border: none;
		border-top: 1px solid var(--border);
		margin: 1rem 0;
	}

	:global(.tiptap.ProseMirror img) {
		max-width: 100%;
		height: auto;
		border-radius: 0.5rem;
		margin: 0.5rem 0;
		border: 1px solid var(--border);
	}

	:global(.tiptap.ProseMirror u) {
		text-decoration: underline;
	}
</style>
