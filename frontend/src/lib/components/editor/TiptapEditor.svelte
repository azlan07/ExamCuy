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
		Sigma,
		Volume2,
		LoaderCircle
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import RichText from '#lib/components/RichText.svelte';
	import FormulaPad from './FormulaPad.svelte';
	import { hasMath } from '#lib/math.js';
	import { isAudio, uploadMedia } from '#lib/media.ts';

	let { 
		content = '', 
		placeholder = 'Memuat editor...', 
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
	let formulaOpen = $state(false);
	let uploading = $state(false);
	let imageInput = $state<HTMLInputElement>();
	let audioInput = $state<HTMLInputElement>();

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

			const Audio = Node.create({
				name: 'audio',
				group: 'block',
				draggable: true,
				atom: true,
				addAttributes: () => ({ src: { default: null } }),
				parseHTML: () => [{ tag: 'audio[src]' }],
				renderHTML: ({ HTMLAttributes }) => ['audio', mergeAttributes(HTMLAttributes, { controls: 'controls' })]
			});

			// A pasted screenshot is uploaded instead of ending up as a huge inline image.
			const takeFiles = (files?: FileList | null) => {
				const media = [...(files ?? [])].filter((f) => /^(image|audio)\//.test(f.type));
				media.reduce((queue, file) => queue.then(() => insertFile(file)), Promise.resolve());
				return media.length > 0;
			};

			editor = new Editor({
				element: editorEl!,
				content,
				editable: !disabled,
				editorProps: {
					handlePaste: (_view: unknown, event: ClipboardEvent) => !event.clipboardData?.getData('text/plain') && takeFiles(event.clipboardData?.files),
					handleDrop: (_view: unknown, event: DragEvent) => {
						const taken = takeFiles(event.dataTransfer?.files);
						if (taken) event.preventDefault();
						return taken;
					}
				},
				extensions: [
					StarterKit.configure({
						heading: { levels: [1, 2, 3] },
						codeBlock: false
					}),
					Underline,
					CustomImage,
					Audio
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

	function insertHtml(html: string) {
		if (editor && !isHtmlMode) {
			editor.chain().focus().insertContent(html).run();
		} else {
			rawHtml += html;
			onUpdate?.(rawHtml);
		}
	}

	async function insertFile(file: File) {
		uploading = true;
		try {
			const url = await uploadMedia(file);
			insertHtml(isAudio(url) ? `<audio controls src="${url}"></audio><p></p>` : `<img src="${url}" alt="Gambar soal">`);
		} catch (e: any) {
			toast.error(e.message);
		} finally {
			uploading = false;
		}
	}

	async function pickFile(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		if (input.files?.[0]) await insertFile(input.files[0]);
		input.value = '';
	}
</script>

<div class="tiptap-editor-container border border-input rounded-xl overflow-hidden bg-card transition-ui focus-within:ring-2 focus-within:ring-primary/40 focus-within:border-primary">
	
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
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {(!isH1 && !isH2 && !isH3) ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Paragraf biasa">
					<Pilcrow class="h-4 w-4" />
				</button>

				<!-- Headings -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 1 }).run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH1 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 1 (H1)">
					<Heading1 class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH2 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 2 (H2)">
					<Heading2 class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isH3 ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Judul 3 (H3)">
					<Heading3 class="h-4 w-4" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Bold, Italic, Underline, Strike, Code -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBold().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBold ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Tebal (Ctrl+B)">
					<Bold class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleItalic().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isItalic ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Miring (Ctrl+I)">
					<Italic class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleMark('underline').run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isUnderline ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Garis Bawah (Ctrl+U)">
					<UnderlineIcon class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleStrike().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isStrike ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Coret">
					<Strikethrough class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleCode().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isCode ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Kode Inline">
					<Code class="h-4 w-4" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Lists & Blocks -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBulletList().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBulletList ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Daftar poin">
					<List class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleOrderedList().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isOrderedList ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Daftar nomor">
					<ListOrdered class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().toggleBlockquote().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {isBlockquote ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Kutipan">
					<Quote class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().setHorizontalRule().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Garis pembatas">
					<Minus class="h-4 w-4" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Image, audio and formula: labelled, since these are what teachers look for. -->
				<button 
					type="button" 
					onclick={() => imageInput?.click()}
					disabled={disabled || uploading}
					class="flex items-center gap-1.5 p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Unggah gambar dari komputer, atau tempel hasil tangkapan layar">
					{#if uploading}<LoaderCircle class="h-4 w-4 animate-spin" /> Mengunggah{:else}<ImageIcon class="h-4 w-4" /> Gambar{/if}
				</button>
				<button 
					type="button" 
					onclick={() => audioInput?.click()}
					disabled={disabled || uploading}
					class="flex items-center gap-1.5 p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Unggah audio untuk soal menyimak (MP3, OGG, WAV, M4A)">
					<Volume2 class="h-4 w-4" /> Audio
				</button>
				<button 
					type="button" 
					onclick={() => (formulaOpen = !formulaOpen)}
					disabled={disabled}
					aria-expanded={formulaOpen}
					class="flex items-center gap-1.5 p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 {formulaOpen ? 'bg-primary/15 text-primary' : 'text-muted-foreground'}"
					title="Sisipkan rumus matematika">
					<Sigma class="h-4 w-4" /> Rumus
				</button>
				<input bind:this={imageInput} type="file" accept="image/png,image/jpeg,image/gif,image/webp" class="hidden" aria-label="Unggah gambar" onchange={pickFile} />
				<input bind:this={audioInput} type="file" accept=".mp3,.ogg,.wav,.m4a,audio/*" class="hidden" aria-label="Unggah audio" onchange={pickFile} />

				<!-- Clear Formatting -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().unsetAllMarks().clearNodes().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-red-500 transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Hapus format">
					<Eraser class="h-4 w-4" />
				</button>

				<span class="w-[1px] h-4 bg-border mx-1"></span>

				<!-- Undo & Redo -->
				<button 
					type="button" 
					onclick={() => editor?.chain().focus().undo().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Urungkan (Ctrl+Z)">
					<Undo class="h-4 w-4" />
				</button>

				<button 
					type="button" 
					onclick={() => editor?.chain().focus().redo().run()}
					disabled={disabled}
					class="p-2 rounded-lg text-xs font-semibold hover:bg-muted hover:text-primary transition-colors cursor-pointer disabled:opacity-40 text-muted-foreground"
					title="Ulangi (Ctrl+Y)">
					<Redo class="h-4 w-4" />
				</button>
			{:else}
				<!-- HTML Mode Active Banner -->
				<div class="flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 text-xs font-mono font-medium">
					<Code2 class="h-4 w-4" />
					<span>Mengedit kode HTML</span>
				</div>
			{/if}

		</div>

		<!-- Right: HTML Toggle Mode Button -->
		<div class="flex items-center gap-1 shrink-0">
			<button 
				type="button" 
				onclick={toggleHtmlMode}
				class="flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-semibold transition-ui cursor-pointer border
					{isHtmlMode 
						? 'bg-primary text-primary-foreground border-primary shadow-sm' 
						: 'bg-background hover:bg-muted text-foreground border-border'}"
				title={isHtmlMode ? "Kembali ke editor visual" : "Edit kode HTML"}>
				{#if isHtmlMode}
					<Eye class="h-4 w-4" />
					<span>Visual</span>
				{:else}
					<Code2 class="h-4 w-4" />
					<span>HTML</span>
				{/if}
			</button>
		</div>

	</div>

	{#if formulaOpen}
		<FormulaPad onInsert={(tex) => { insertHtml(tex.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')); formulaOpen = false; }} onClose={() => (formulaOpen = false)} />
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
				class="w-full p-3 font-mono text-xs leading-relaxed bg-background/90 text-foreground border border-border rounded-xl focus:outline-none focus:ring-2 focus:ring-primary/40 focus:border-primary transition-ui resize-y"
			></textarea>
		</div>
	{/if}

	{#if hasMath(rawHtml)}
		<div class="border-t border-border bg-muted/40 px-4 py-3">
			<p class="mb-1 text-xs font-semibold text-muted-foreground">Yang dilihat siswa</p>
			<RichText html={rawHtml} class="text-sm" />
		</div>
	{/if}

	<p class="border-t border-border px-4 py-1.5 text-xs text-muted-foreground tabular-nums">{wordCount} kata, {charCount} karakter</p>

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

	:global(.tiptap.ProseMirror audio) {
		display: block;
		width: 100%;
		max-width: 30rem;
		margin: 0.5rem 0;
	}

	:global(.tiptap.ProseMirror .ProseMirror-selectednode) {
		outline: 2px solid var(--primary);
	}

	:global(.tiptap.ProseMirror u) {
		text-decoration: underline;
	}
</style>
