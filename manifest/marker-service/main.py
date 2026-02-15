import os
import tempfile
import uuid
from typing import Optional, List
from pathlib import Path
from datetime import datetime

import uvicorn
from fastapi import FastAPI, File, UploadFile, Form, HTTPException
from fastapi.responses import JSONResponse
from pydantic import BaseModel

# Marker imports
from marker.converters.pdf import PdfConverter
from marker.models import create_model_dict
from marker.output import text_from_rendered
from marker.config.parser import ConfigParser

app = FastAPI(title="Marker Document Converter", description="Fast and accurate document conversion service")

# Global model dictionary
model_dict = None

# 输出目录设置
OUTPUT_DIR = Path("/app/pdf_trans_markdown")
OUTPUT_DIR.mkdir(parents=True, exist_ok=True)


class ConversionRequest(BaseModel):
    output_format: str = "markdown"
    page_range: Optional[str] = None
    paginate_output: bool = False
    use_llm: bool = False
    force_ocr: bool = False
    strip_existing_ocr: bool = False
    disable_image_extraction: bool = False
    debug: bool = False


class ConversionResponse(BaseModel):
    success: bool
    message: str
    content: Optional[str] = None
    metadata: Optional[dict] = None
    images_extracted: Optional[List[str]] = None
    saved_file_path: Optional[str] = None


def initialize_models():
    """Initialize Marker models"""
    global model_dict
    if model_dict is None:
        print("Initializing Marker models...")
        model_dict = create_model_dict()
        print("Models initialized successfully!")


def save_uploaded_file(upload_file: UploadFile) -> str:
    """Save uploaded file to temporary location"""
    with tempfile.NamedTemporaryFile(delete=False, suffix=os.path.splitext(upload_file.filename)[1]) as tmp_file:
        tmp_file.write(upload_file.file.read())
        return tmp_file.name


def cleanup_temp_file(file_path: str):
    """Clean up temporary file"""
    try:
        if os.path.exists(file_path):
            os.unlink(file_path)
    except Exception as e:
        print(f"Warning: Could not clean up temp file {file_path}: {e}")


@app.on_event("startup")
async def startup_event():
    """Initialize models on startup"""
    initialize_models()


@app.get("/")
async def root():
    """Health check endpoint"""
    return {
        "message": "Marker Document Converter Service",
        "status": "running",
        "models_loaded": model_dict is not None
    }


@app.post("/convert/document", response_model=ConversionResponse)
async def convert_document(
    file: UploadFile = File(...),
    output_format: str = Form("markdown"),
    page_range: Optional[str] = Form(None),
    paginate_output: bool = Form(False),
    use_llm: bool = Form(False),
    force_ocr: bool = Form(False),
    strip_existing_ocr: bool = Form(False),
    disable_image_extraction: bool = Form(False),
    debug: bool = Form(False)
):
    """Convert uploaded document to specified format"""
    
    # Validate file
    if not file:
        raise HTTPException(status_code=400, detail="No file provided")
    
    if not file.filename:
        raise HTTPException(status_code=400, detail="File must have a name")
    
    # Validate output format
    valid_formats = ["markdown", "json", "html", "chunks"]
    if output_format not in valid_formats:
        raise HTTPException(
            status_code=400, 
            detail=f"Invalid output format. Must be one of: {valid_formats}"
        )
    
    temp_file_path = None
    try:
        # Save uploaded file
        temp_file_path = save_uploaded_file(file)
        print(f"Processing file: {file.filename}")
        
        # Configure Marker
        config = {
            "output_format": output_format,
            "paginate_output": paginate_output,
            "use_llm": use_llm,
            "force_ocr": force_ocr,
            "strip_existing_ocr": strip_existing_ocr,
            "disable_image_extraction": disable_image_extraction,
            "debug": debug
        }
        
        if page_range:
            config["page_range"] = page_range
        
        config_parser = ConfigParser(config)
        
        # Create converter
        converter = PdfConverter(
            config=config_parser.generate_config_dict(),
            artifact_dict=model_dict,
            processor_list=config_parser.get_processors(),
            renderer=config_parser.get_renderer()
        )
        
        # Convert document
        rendered = converter(temp_file_path)
        text, metadata, images = text_from_rendered(rendered)
        
        # Process images if extracted
        image_info = []
        if images and not disable_image_extraction:
            for i, (img_name, img_data) in enumerate(images.items()):
                image_info.append({
                    "name": img_name,
                    "size": len(img_data) if img_data else 0
                })
        
        # 处理 metadata - 确保是字典类型
        metadata_dict = {}
        if metadata is not None:
            try:
                if hasattr(metadata, 'dict'):
                    metadata_dict = metadata.dict()
                elif isinstance(metadata, dict):
                    metadata_dict = metadata
                else:
                    # 如果是其他类型，放入字典中
                    metadata_dict = {'value': str(metadata)}
            except Exception:
                # fallback
                metadata_dict = {'raw_metadata': str(metadata)}
        
        # 保存转换后的markdown文件
        saved_file_path = None
        if output_format == "markdown" and text:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            safe_filename = "".join(c for c in file.filename if c.isalnum() or c in (' ', '-', '_')).rstrip()
            md_filename = f"{timestamp}_{safe_filename}.md"
            md_filepath = OUTPUT_DIR / md_filename
            
            try:
                with open(md_filepath, 'w', encoding='utf-8') as f:
                    f.write(text)
                saved_file_path = str(md_filepath)
                print(f"Saved markdown file: {saved_file_path}")
            except Exception as save_error:
                print(f"Warning: Failed to save markdown file: {save_error}")
        
        return ConversionResponse(
            success=True,
            message=f"Successfully converted {file.filename} to {output_format}",
            content=text,
            metadata=metadata_dict,
            images_extracted=image_info,
            saved_file_path=saved_file_path
        )
        
    except Exception as e:
        error_msg = f"Conversion failed: {str(e)}"
        print(error_msg)
        raise HTTPException(status_code=500, detail=error_msg)
    
    finally:
        # Clean up temporary file
        if temp_file_path:
            cleanup_temp_file(temp_file_path)


@app.post("/convert/batch", response_model=List[ConversionResponse])
async def convert_batch_documents(
    files: List[UploadFile] = File(...),
    output_format: str = Form("markdown"),
    use_llm: bool = Form(False)
):
    """Convert multiple documents in batch"""
    
    if not files:
        raise HTTPException(status_code=400, detail="No files provided")
    
    if len(files) > 10:
        raise HTTPException(status_code=400, detail="Maximum 10 files allowed per batch")
    
    results = []
    temp_files = []
    
    try:
        # Save all files first
        for file in files:
            if not file.filename:
                results.append(ConversionResponse(
                    success=False,
                    message="File must have a name",
                    content=None
                ))
                continue
            
            temp_path = save_uploaded_file(file)
            temp_files.append((temp_path, file.filename))
        
        # Process each file
        for temp_path, filename in temp_files:
            try:
                config = {
                    "output_format": output_format,
                    "use_llm": use_llm
                }
                config_parser = ConfigParser(config)
                
                converter = PdfConverter(
                    config=config_parser.generate_config_dict(),
                    artifact_dict=model_dict,
                    processor_list=config_parser.get_processors(),
                    renderer=config_parser.get_renderer()
                )
                
                rendered = converter(temp_path)
                text, metadata, images = text_from_rendered(rendered)
                
                image_info = []
                if images:
                    for img_name, img_data in images.items():
                        image_info.append({
                            "name": img_name,
                            "size": len(img_data) if img_data else 0
                        })
                
                # 处理 metadata - 确保是字典类型
                metadata_dict = {}
                if metadata is not None:
                    try:
                        if hasattr(metadata, 'dict'):
                            metadata_dict = metadata.dict()
                        elif isinstance(metadata, dict):
                            metadata_dict = metadata
                        else:
                            # 如果是其他类型，放入字典中
                            metadata_dict = {'value': str(metadata)}
                    except Exception:
                        # fallback
                        metadata_dict = {'raw_metadata': str(metadata)}
                
                # 保存转换后的markdown文件
                saved_file_path = None
                if output_format == "markdown" and text:
                    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
                    safe_filename = "".join(c for c in filename if c.isalnum() or c in (' ', '-', '_')).rstrip()
                    md_filename = f"{timestamp}_{safe_filename}.md"
                    md_filepath = OUTPUT_DIR / md_filename
                    
                    try:
                        with open(md_filepath, 'w', encoding='utf-8') as f:
                            f.write(text)
                        saved_file_path = str(md_filepath)
                        print(f"Saved markdown file: {saved_file_path}")
                    except Exception as save_error:
                        print(f"Warning: Failed to save markdown file {filename}: {save_error}")
                
                results.append(ConversionResponse(
                    success=True,
                    message=f"Successfully converted {filename} to {output_format}",
                    content=text,
                    metadata=metadata_dict,
                    images_extracted=image_info,
                    saved_file_path=saved_file_path
                ))
                
            except Exception as e:
                results.append(ConversionResponse(
                    success=False,
                    message=f"Failed to convert {filename}: {str(e)}",
                    content=None
                ))
    
    finally:
        # Clean up all temporary files
        for temp_path, _ in temp_files:
            cleanup_temp_file(temp_path)
    
    return results


@app.get("/health")
async def health_check():
    """Detailed health check"""
    return {
        "status": "healthy",
        "models_loaded": model_dict is not None,
        "service": "Marker Document Converter"
    }


if __name__ == "__main__":
    print("Starting Marker Document Converter Service on port 8002...")
    print(f"Output directory: {OUTPUT_DIR}")
    uvicorn.run(app, host="0.0.0.0", port=8002)
