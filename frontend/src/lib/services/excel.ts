export type ExportColumn = {
	header: string;
	key: string;
	width?: number;
};

export type ExportData = Record<string, unknown>[];

export async function exportToExcel(
	data: ExportData,
	columns: ExportColumn[],
	filename = 'export.xlsx'
) {
	const ExcelJS = await import('exceljs');
	const workbook = new ExcelJS.Workbook();
	const sheet = workbook.addWorksheet('Sheet 1');

	sheet.columns = columns.map((col) => ({
		header: col.header,
		key: col.key,
		width: col.width ?? 20
	}));

	sheet.addRows(data);

	sheet.getRow(1).font = { bold: true };

	const buffer = await workbook.xlsx.writeBuffer();
	const blob = new Blob([buffer], {
		type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
	});
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = filename;
	a.click();
	URL.revokeObjectURL(url);
}
