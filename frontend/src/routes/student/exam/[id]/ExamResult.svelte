<script lang="ts">
	import { ShieldAlert, ArrowLeft, FileText, CheckSquare, ArrowLeftRight } from 'lucide-svelte';
	import { parseStored } from '#lib/utils.ts';
	import { goto } from '$app/navigation';

	let { exam, examResult, resultQuestions, resultVisibility, onBack }: {
		exam: any;
		examResult: any;
		resultQuestions: any[];
		resultVisibility: string;
		onBack: () => void;
	} = $props();
</script>

<!-- Beautiful Results and Explanation View -->
<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 shadow-sm">
	<div class="space-y-1">
		<span class="text-xs font-bold text-primary uppercase tracking-widest">Hasil Ujian Uraian & Objektif</span>
		<h1 class="text-xl font-bold text-foreground">{exam.title}</h1>
	</div>
	
	<div class="flex items-center gap-3">
		<span class="px-4 py-2 rounded-xl text-xs font-bold border uppercase tracking-wider
			{examResult.is_passed 
				? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
				: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
			{examResult.is_passed ? 'LULUS (PASS)' : 'TIDAK LULUS (FAIL)'}
		</span>

		<button 
			onclick={onBack} 
			class="px-4 py-2.5 rounded-xl bg-muted/70 border border-border hover:bg-muted text-foreground text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5">
			<ArrowLeft class="w-3.5 h-3.5" />
			<span>Ringkasan Konfirmasi</span>
		</button>

		<button onclick={() => goto('/student/dashboard')} class="px-5 py-2.5 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-bold transition-all cursor-pointer">
			Kembali ke Dasbor
		</button>
	</div>
</div>

<!-- Score metrics card -->
<div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
	<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1">
		<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Total Skor Anda</span>
		<p class="text-3xl font-extrabold text-foreground">{examResult.total_score} <span class="text-base font-medium text-muted-foreground">/ {examResult.max_grade || exam?.max_grade || 100} Poin</span></p>
	</div>

	<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1">
		<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Persentase</span>
		<p class="text-3xl font-extrabold text-primary">{examResult.percentage}%</p>
	</div>

	<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1">
		<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">KKM Kelulusan</span>
		<p class="text-3xl font-extrabold text-muted-foreground">&gt;= {exam.passing_score}%</p>
	</div>
</div>

<!-- Question Details & Explanations Grouped by Type -->
{#if resultVisibility !== 'score_only' && resultQuestions && resultQuestions.length > 0}
	{@const mcResults = resultQuestions.filter((q) => q.type === 'multiple_choice')}
	{@const matchResults = resultQuestions.filter((q) => q.type === 'matching')}
	{@const essayResults = resultQuestions.filter((q) => q.type === 'essay' || q.type === 'short_answer')}

	<div class="space-y-8">
		<div class="border-b border-border pb-2">
			<h2 class="text-sm font-bold text-foreground uppercase tracking-wider">
				{resultVisibility === 'answers' ? 'Ulasan Jawaban Anda Berdasarkan Tipe Soal' : 'Pembahasan & Hasil Detail Berdasarkan Tipe Soal'}
			</h2>
		</div>

		<!-- Bagian I: Pilihan Ganda (Objektif) -->
		{#if mcResults.length > 0}
			<div class="space-y-4">
				<div class="flex items-center justify-between border-b border-border pb-3">
					<div class="flex items-center gap-2">
						<div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-500 flex items-center justify-center">
							<CheckSquare class="w-4 h-4" />
						</div>
						<div>
							<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">
								Bagian I: Pilihan Ganda (Objektif)
							</h3>
							<p class="text-xs text-muted-foreground">
								{mcResults.length} Soal • {resultVisibility === 'full_review' ? 'Dikoreksi Otomatis oleh Sistem' : 'Ulasan Pilihan Jawaban'}
							</p>
						</div>
					</div>
				</div>

				<div class="space-y-4">
					{#each mcResults as q, index}
						<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
							<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
								<div class="flex items-center gap-2">
									<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
										No. {index + 1}
									</span>
									<span class="text-xs text-muted-foreground font-semibold">
										Pilihan Ganda ({q.points} Poin)
									</span>
								</div>

								<!-- Score Box -->
								<div>
									{#if resultVisibility === 'full_review'}
										{#if q.student_score != null}
											<div class="flex items-center gap-2">
												<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border bg-muted/40">
													<span class="text-xs uppercase font-bold text-muted-foreground">Nilai:</span>
													<span class="font-mono font-bold text-sm text-foreground">{q.student_score}</span>
													<span class="text-xs text-muted-foreground font-semibold">/ {q.points} Max</span>
												</div>
												<span class="px-2.5 py-1 rounded-lg text-xs font-bold border flex items-center gap-1
													{q.student_is_correct 
														? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
														: q.student_score > 0 
															? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20'
															: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
													{q.student_is_correct ? 'Benar (Sistem)' : q.student_score > 0 ? 'Sebagian' : 'Salah (Sistem)'}
												</span>
											</div>
										{:else}
											<span class="px-2.5 py-1 rounded-lg text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20">
												Belum Dinilai
											</span>
										{/if}
									{/if}
								</div>
							</div>

							<!-- Question behavioral insights / stats -->
							<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
								<span class="flex items-center gap-1.5">
									⏱️ Durasi pengerjaan: <strong class="text-foreground">{q.student_time_spent_seconds || 0} detik</strong>
								</span>
								<span class="text-muted-foreground/30">•</span>
								<span class="flex items-center gap-1.5">
									🚩 Ragu-ragu:

									<strong
										class={q.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}
									>{q.student_flagged ? 'Ya' : 'Tidak'}</strong>
								</span>
								{#if q.student_answered_at}
									<span class="text-muted-foreground/30">•</span>
									<span class="flex items-center gap-1.5">
										📅 Terakhir dijawab: <strong class="text-foreground">{new Date(q.student_answered_at).toLocaleString('id-ID')}</strong>
									</span>
								{/if}
							</div>

							<div class="text-xs text-foreground html-content prose prose-sm dark:prose-invert leading-relaxed">
								{@html q.content}
								{#if q.explanation}
									<div class="mt-2 text-xs text-muted-foreground border-l-4 border-primary pl-3 html-content"><strong>Pembahasan:</strong> {@html q.explanation}</div>
								{/if}
							</div>

							<div class="grid grid-cols-1 gap-2.5 pt-2">
								{#each q.options as opt, optIdx}
									{@const isStudentChosen = q.student_answer === opt.id}
									{@const isCorrectOption = opt.is_correct}
									<div class="p-3.5 border rounded-xl text-xs flex items-center justify-between
										{resultVisibility === 'full_review' && isCorrectOption
											? 'bg-emerald-500/15 border-emerald-500 text-emerald-800 dark:text-emerald-300 font-medium'
											: isStudentChosen
												? resultVisibility === 'full_review'
													? 'bg-red-500/15 border-red-500 text-red-800 dark:text-red-300 font-medium'
													: 'bg-primary/10 border-primary text-primary font-medium'
												: 'bg-muted/15 border-border text-foreground'}"
									>
										<div class="flex items-center space-x-3">
											<span class="font-bold border border-current rounded h-5 w-5 flex items-center justify-center text-xs shrink-0">{String.fromCharCode(65 + optIdx)}</span>
											<span class="html-content">{@html opt.text}</span>
										</div>

										<div class="text-xs uppercase font-bold tracking-wide">
											{#if resultVisibility === 'full_review'}
												{#if isCorrectOption && isStudentChosen}
													<span class="text-emerald-600 dark:text-emerald-400">✓ Jawaban Anda Benar</span>
												{:else if isCorrectOption}
													<span class="text-emerald-600 dark:text-emerald-400">Kunci Jawaban</span>
												{:else if isStudentChosen}
													<span class="text-red-600 dark:text-red-400">✗ Jawaban Anda Salah</span>
												{/if}
											{:else if isStudentChosen}
												<span class="text-primary">✓ Jawaban Anda</span>
											{/if}
										</div>
									</div>
								{/each}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Bagian II: Menjodohkan (Matching) -->
		{#if matchResults.length > 0}
			<div class="space-y-4">
				<div class="flex items-center justify-between border-b border-border pb-3">
					<div class="flex items-center gap-2">
						<div class="w-8 h-8 rounded-xl bg-purple-500/10 text-purple-500 flex items-center justify-center">
							<ArrowLeftRight class="w-4 h-4" />
						</div>
						<div>
							<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">
								Bagian II: Menjodohkan (Matching)
							</h3>
							<p class="text-xs text-muted-foreground">
								{matchResults.length} Soal • {resultVisibility === 'full_review' ? 'Dikoreksi Otomatis oleh Sistem Berdasarkan Pasangan' : 'Ulasan Pasangan Jawaban'}
							</p>
						</div>
					</div>
				</div>

				<div class="space-y-4">
					{#each matchResults as q, index}
						<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
							<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
								<div class="flex items-center gap-2">
									<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
										No. {index + 1}
									</span>
									<span class="text-xs text-muted-foreground font-semibold">
										Menjodohkan ({q.points} Poin)
									</span>
								</div>

								<!-- Score Box -->
								<div>
									{#if resultVisibility === 'full_review'}
										{#if q.student_score != null}
											<div class="flex items-center gap-2">
												<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border bg-muted/40">
													<span class="text-xs uppercase font-bold text-muted-foreground">Nilai:</span>
													<span class="font-mono font-bold text-sm text-foreground">{q.student_score}</span>
													<span class="text-xs text-muted-foreground font-semibold">/ {q.points} Max</span>
												</div>
												<span class="px-2.5 py-1 rounded-lg text-xs font-bold border flex items-center gap-1
													{q.student_score === q.points
														? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
														: q.student_score > 0 
															? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20'
															: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
													{q.student_score === q.points ? 'Sempurna (Sistem)' : q.student_score > 0 ? 'Sebagian Benar' : 'Salah (Sistem)'}
												</span>
											</div>
										{:else}
											<span class="px-2.5 py-1 rounded-lg text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20">
												Belum Dinilai
											</span>
										{/if}
									{/if}
								</div>
							</div>

							<!-- Question behavioral insights / stats -->
							<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
								<span class="flex items-center gap-1.5">
									⏱️ Durasi pengerjaan: <strong class="text-foreground">{q.student_time_spent_seconds || 0} detik</strong>
								</span>
								<span class="text-muted-foreground/30">•</span>
								<span class="flex items-center gap-1.5">
									🚩 Ragu-ragu:

									<strong
										class={q.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}
									>{q.student_flagged ? 'Ya' : 'Tidak'}</strong>
								</span>
								{#if q.student_answered_at}
									<span class="text-muted-foreground/30">•</span>
									<span class="flex items-center gap-1.5">
										📅 Terakhir dijawab: <strong class="text-foreground">{new Date(q.student_answered_at).toLocaleString('id-ID')}</strong>
									</span>
								{/if}
							</div>

							<div class="text-xs text-foreground html-content prose prose-sm dark:prose-invert leading-relaxed">
								{@html q.content}
								{#if q.explanation}
									<div class="mt-2 text-xs text-muted-foreground border-l-4 border-primary pl-3 html-content"><strong>Pembahasan:</strong> {@html q.explanation}</div>
								{/if}
							</div>

							<div class="space-y-2.5 pt-2">
								<span class="text-xs font-bold text-muted-foreground uppercase">Pasangan yang Benar & Jawaban Anda:</span>
								{#each q.match_pairs as pair}
									{@const studentMatchedRight = q.student_answer ? parseStored(q.student_answer)?.[pair.left_text] : undefined}
									{@const isMatchCorrect = studentMatchedRight === pair.right_text}
									<div class="flex flex-col sm:flex-row sm:items-center justify-between bg-muted/20 border border-border p-3.5 rounded-xl text-xs gap-3">
										<div class="space-y-0.5 sm:w-1/3">
											<span class="font-medium text-muted-foreground uppercase text-xs">Item Kiri</span>
											<p class="font-bold">{pair.left_text}</p>
										</div>
										
										{#if resultVisibility === 'full_review'}
											<div class="space-y-0.5 sm:w-1/3">
												<span class="font-medium text-muted-foreground uppercase text-xs">Kunci Pasangan</span>
												<p class="font-bold text-emerald-600 dark:text-emerald-400">{pair.right_text}</p>
											</div>
										{/if}

										<div
											class="space-y-0.5 sm:w-1/3 text-right sm:text-left"
										>
											<span
												class="font-medium text-muted-foreground uppercase text-xs"
											>Jawaban Anda</span>

											<p
												class="font-bold {resultVisibility === 'full_review'
													? isMatchCorrect
														? 'text-emerald-600 dark:text-emerald-400'
														: 'text-red-500'
													: 'text-primary'}"
											>{studentMatchedRight || '[Tidak dipilih]'}</p>
										</div>
									</div>
								{/each}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Bagian III: Soal Uraian / Esai -->
		{#if essayResults.length > 0}
			<div class="space-y-4">
				<div class="flex items-center justify-between border-b border-border pb-3">
					<div class="flex items-center gap-2">
						<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center">
							<FileText class="w-4 h-4" />
						</div>
						<div>
							<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">
								Bagian III: Soal Uraian / Esai
							</h3>
							<p class="text-xs text-muted-foreground">
								{essayResults.length} Soal • Dinilai Manual oleh Guru
							</p>
						</div>
					</div>
				</div>

				<div class="space-y-4">
					{#each essayResults as q, index}
						<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
							<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
								<div class="flex items-center gap-2">
									<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
										No. {index + 1}
									</span>
									<span class="text-xs text-muted-foreground font-semibold">
										Uraian / Esai ({q.points} Poin)
									</span>
								</div>

								<!-- Score Box -->
								<div>
									{#if resultVisibility === 'full_review'}
										{#if q.student_score != null}
											<div class="flex items-center gap-2">
												<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border bg-muted/40">
													<span class="text-xs uppercase font-bold text-muted-foreground">Nilai:</span>
													<span class="font-mono font-bold text-sm text-foreground">{q.student_score}</span>
													<span class="text-xs text-muted-foreground font-semibold">/ {q.points} Max</span>
												</div>
												<span class="px-2.5 py-1 rounded-lg text-xs font-bold border bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20">
													Dinilai Guru
												</span>
											</div>
										{:else}
											<span class="px-2.5 py-1 rounded-lg text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20">
												Menunggu Penilaian Guru
											</span>
										{/if}
									{/if}
								</div>
							</div>

							<!-- Question behavioral insights / stats -->
							<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
								<span class="flex items-center gap-1.5">
									⏱️ Durasi pengerjaan: <strong class="text-foreground">{q.student_time_spent_seconds || 0} detik</strong>
								</span>
								<span class="text-muted-foreground/30">•</span>
								<span class="flex items-center gap-1.5">
									🚩 Ragu-ragu:

									<strong
										class={q.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}
									>{q.student_flagged ? 'Ya' : 'Tidak'}</strong>
								</span>
								{#if q.student_answered_at}
									<span class="text-muted-foreground/30">•</span>
									<span class="flex items-center gap-1.5">
										📅 Terakhir dijawab: <strong class="text-foreground">{new Date(q.student_answered_at).toLocaleString('id-ID')}</strong>
									</span>
								{/if}
							</div>

							<div class="text-xs text-foreground html-content prose prose-sm dark:prose-invert leading-relaxed">
								{@html q.content}
								{#if q.explanation}
									<div class="mt-2 text-xs text-muted-foreground border-l-4 border-primary pl-3 html-content"><strong>Pembahasan:</strong> {@html q.explanation}</div>
								{/if}
							</div>

							<div class="space-y-3 pt-2">
								<div class="bg-primary/5 border border-primary/10 p-4 rounded-xl space-y-1.5">
									<span class="text-xs font-bold text-primary uppercase">Jawaban Uraian Anda:</span>
									<p class="text-xs italic whitespace-pre-wrap">"{q.student_answer || '[Anda tidak menjawab soal ini]'}"</p>
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	</div>
{/if}
