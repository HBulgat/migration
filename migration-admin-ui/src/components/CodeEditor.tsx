import React from 'react';
import Editor from '@monaco-editor/react';
import { FormatPainterOutlined } from '@ant-design/icons';
import { Button, Space, message } from 'antd';

interface CodeEditorProps {
  value?: string;
  onChange?: (val: string) => void;
  language?: 'json' | 'javascript' | 'plaintext';
  height?: number | string;
  showFormatJSON?: boolean;
  showLineNumbers?: boolean;
  readOnly?: boolean;
}

export default function CodeEditor({
  value = '',
  onChange,
  language = 'json',
  height = 180,
  showFormatJSON = false,
  showLineNumbers = false,
  readOnly = false,
}: CodeEditorProps) {
  const handleFormat = () => {
    try {
      const formatted = JSON.stringify(JSON.parse(value), null, 2);
      onChange?.(formatted);
      message.success('JSON 已格式化');
    } catch {
      message.error('JSON 语法有误，无法格式化');
    }
  };

  return (
    <div>
      {showFormatJSON && !readOnly && (
        <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 6 }}>
          <Space size={8}>
            <Button size="small" icon={<FormatPainterOutlined />} onClick={handleFormat}>
              格式化 JSON
            </Button>
          </Space>
        </div>
      )}
      <div
        style={{
          border: '1px solid #d9d9d9',
          borderRadius: 8,
          overflow: 'hidden',
          background: '#ffffff',
        }}
      >
        <Editor
          height={typeof height === 'number' ? `${height}px` : height}
          language={language}
          theme="vs-light"
          value={value}
          onChange={(v) => onChange?.(v ?? '')}
          options={{
            readOnly,
            minimap: { enabled: false },
            fontSize: 13,
            tabSize: 2,
            lineNumbers: showLineNumbers ? 'on' : 'off',
            glyphMargin: false,
            folding: showLineNumbers,
            lineDecorationsWidth: showLineNumbers ? 10 : 12,
            lineNumbersMinChars: showLineNumbers ? 3 : 0,
            scrollBeyondLastLine: false,
            wordWrap: 'on',
            automaticLayout: true,
            padding: { top: 10, bottom: 10 },
          }}
        />
      </div>
    </div>
  );
}
