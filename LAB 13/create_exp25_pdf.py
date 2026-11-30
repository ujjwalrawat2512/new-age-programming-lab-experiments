from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.platypus import Paragraph, Preformatted, SimpleDocTemplate, Spacer

PDF_PATH = r"d:\lab7\Exp25_Code_and_Output.pdf"
SOURCE_PATH = r"d:\lab7\Exp25.kt"

with open(SOURCE_PATH, "r", encoding="utf-8") as source_file:
    source = source_file.read()

output = """Hello Kotlin!!!
Department: IT
Experience: 7 years
Bonus rate: 20.0%
Bonus amount: 10000.0
Enter an integer: 1234
Digit sum: 10
Digit count: 4
Average of digits: 2.5"""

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
    fontSize=8.5,
    leading=11,
    leftIndent=2 * mm,
    rightIndent=2 * mm,
    borderColor=colors.HexColor("#D1D5DB"),
    borderWidth=0.5,
    borderPadding=5,
    backColor=colors.HexColor("#F8FAFC"),
)

story = [
    Paragraph("Exp 25: Kotlin Basics", title_style),
    Spacer(1, 5 * mm),
    Paragraph("Source Code", heading_style),
    Spacer(1, 2 * mm),
    Preformatted(source, code_style),
    Spacer(1, 5 * mm),
    Paragraph("Sample Input and Output", heading_style),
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
    title="Exp 25 Kotlin Basics",
    author="Copilot",
)
doc.build(story)
print(PDF_PATH)
