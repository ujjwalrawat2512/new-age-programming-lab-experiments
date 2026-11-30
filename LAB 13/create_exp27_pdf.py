from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.platypus import Paragraph, Preformatted, SimpleDocTemplate, Spacer

PDF_PATH = r"d:\lab7\Exp27_Code_and_Output.pdf"
SOURCE_PATH = r"d:\lab7\Exp27.kt"

with open(SOURCE_PATH, "r", encoding="utf-8") as source_file:
    source = source_file.read()

output = """Student 1
Enter roll number: 101
Enter name: Aarav
Enter course: B.Tech
Enter percentage: 85.5
--------------------------------
Roll Number : 101
Name        : Aarav
Course      : B.Tech
Percentage  : 85.5%
--------------------------------

Student 2
Enter roll number: 102
Enter name: Meera
Enter course: BCA
Enter percentage: 78.0
--------------------------------
Roll Number : 102
Name        : Meera
Course      : BCA
Percentage  : 78.0%
--------------------------------"""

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
    fontSize=8,
    leading=10.5,
    leftIndent=2 * mm,
    rightIndent=2 * mm,
    borderColor=colors.HexColor("#D1D5DB"),
    borderWidth=0.5,
    borderPadding=5,
    backColor=colors.HexColor("#F8FAFC"),
)

story = [
    Paragraph("Exp 27: Student Class in Kotlin", title_style),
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
    title="Exp 27 Student Class",
    author="Copilot",
)
doc.build(story)
print(PDF_PATH)
