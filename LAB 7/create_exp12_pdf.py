from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.platypus import Paragraph, Preformatted, SimpleDocTemplate, Spacer

PDF_PATH = r"d:\lab7\Exp12_Code_and_Output.pdf"
SOURCE_PATH = r"d:\lab7\Exp12.fsx"

with open(SOURCE_PATH, "r", encoding="utf-8") as source_file:
    source = source_file.read()

output = """Experiment 12: Higher-Order Functions

List.map - square each element
List 1: [1; 2; 3; 4; 5] => [1; 4; 9; 16; 25]
List 2: [6; 7; 8; 9; 10] => [36; 49; 64; 81; 100]

List.filter - retain even elements
List 1: [1; 2; 3; 4; 5] => [2; 4]
List 2: [6; 7; 8; 9; 10] => [6; 8; 10]

List.fold - find the sum of the elements
List 1: [1; 2; 3; 4; 5] => 15
List 2: [6; 7; 8; 9; 10] => 40"""

styles = getSampleStyleSheet()
title_style = ParagraphStyle(
    "TitleCustom",
    parent=styles["Title"],
    alignment=TA_CENTER,
    fontName="Helvetica-Bold",
    fontSize=16,
    leading=20,
    textColor=colors.HexColor("#1F2937"),
)
heading_style = ParagraphStyle(
    "HeadingCustom",
    parent=styles["Heading2"],
    fontName="Helvetica-Bold",
    fontSize=12,
    leading=15,
    textColor=colors.HexColor("#1F2937"),
)
code_style = ParagraphStyle(
    "CodeCustom",
    parent=styles["Code"],
    fontName="Courier",
    fontSize=9,
    leading=12,
    leftIndent=2 * mm,
    rightIndent=2 * mm,
    borderColor=colors.HexColor("#D1D5DB"),
    borderWidth=0.5,
    borderPadding=5,
    backColor=colors.HexColor("#F8FAFC"),
)

story = [
    Paragraph("Exp 12: Higher-Order Functions in F#", title_style),
    Spacer(1, 5 * mm),
    Paragraph("Source Code", heading_style),
    Spacer(1, 2 * mm),
    Preformatted(source, code_style),
    Spacer(1, 5 * mm),
    Paragraph("Program Output", heading_style),
    Spacer(1, 2 * mm),
    Preformatted(output, code_style),
]

doc = SimpleDocTemplate(
    PDF_PATH,
    pagesize=A4,
    rightMargin=15 * mm,
    leftMargin=15 * mm,
    topMargin=15 * mm,
    bottomMargin=15 * mm,
    title="Exp 12 F# Higher-Order Functions",
    author="Copilot",
)
doc.build(story)
print(PDF_PATH)
