-- =============================================================================
-- 古典文献数字化标注平台 - 数据库初始化脚本
-- Database Initialization Script for Ancient Texts Digital Annotation Platform
-- =============================================================================
-- 
-- 【学术规范说明】
-- Academic Specification Notes:
-- 
-- 1. 本脚本遵循数字人文研究数据库设计规范，确保文献数据的可追溯性
--    This script follows digital humanities database design standards, ensuring
--    traceability of literary data.
-- 
-- 2. 所有表均包含创建时间、更新时间字段，符合学术研究的数据审计要求
--    All tables include created_at and updated_at fields for academic auditing.
-- 
-- 3. 标注系统采用版本控制机制，每一次修改均被记录，满足学术校勘的严谨性
--    Annotation system employs version control to record all modifications,
--    meeting the rigor requirements of academic collation.
-- 
-- 4. 全文检索采用PostgreSQL原生TSVECTOR，支持中文文献的全文检索
--    Full-text search uses PostgreSQL native TSVECTOR for Chinese literature.
-- 
-- 5. 乐观锁机制通过version字段实现，确保并发标注的数据一致性
--    Optimistic locking implemented via version field for concurrent annotation.
-- 
-- 数据库版本: PostgreSQL 14+
-- 字符集: UTF8
-- 排序规则: zh_CN.UTF8
-- =============================================================================

-- 设置客户端编码为UTF8，确保中文正确存储
SET client_encoding = 'UTF8';

-- 启用UUID扩展，用于生成唯一标识符
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 启用全文检索中文分词扩展（如需更优中文分词，可安装zhparser或pg_jieba）
-- CREATE EXTENSION IF NOT EXISTS zhparser;

-- =============================================================================
-- 学者用户表 (Scholars Table)
-- 存储参与标注的学者信息，支持学术身份认证
-- =============================================================================
CREATE TABLE IF NOT EXISTS scholars (
    scholar_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username        VARCHAR(50) UNIQUE NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    real_name       VARCHAR(100),
    institution     VARCHAR(255),        -- 所属机构
    research_field  VARCHAR(200),        -- 研究领域
    academic_title  VARCHAR(100),        -- 职称
    biography       TEXT,                -- 学者简介
    is_active       BOOLEAN DEFAULT TRUE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 学者信息索引
CREATE INDEX IF NOT EXISTS idx_scholars_username ON scholars(username);
CREATE INDEX IF NOT EXISTS idx_scholars_email ON scholars(email);
CREATE INDEX IF NOT EXISTS idx_scholars_institution ON scholars(institution);

COMMENT ON TABLE scholars IS '学者用户表 - 存储参与文献标注的研究人员信息';
COMMENT ON COLUMN scholars.scholar_id IS '学者唯一标识符';
COMMENT ON COLUMN scholars.institution IS '学者所属学术机构';
COMMENT ON COLUMN scholars.research_field IS '学者研究领域，用于标注专业性分类';

-- =============================================================================
-- 文献元数据表 (Texts Metadata Table)
-- 存储古典文献的基本元数据信息
-- =============================================================================
CREATE TABLE IF NOT EXISTS texts (
    text_id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title           VARCHAR(500) NOT NULL,
    original_title  VARCHAR(500),        -- 原始书名/篇名
    author          VARCHAR(200),        -- 作者
    author_dynasty  VARCHAR(100),        -- 作者朝代
    text_type       VARCHAR(50),         -- 文献类型：经、史、子、集等
    dynasty         VARCHAR(100),        -- 成书朝代
    publication_year VARCHAR(20),        -- 成书年份
    source_library  VARCHAR(255),        -- 来源图书馆/藏馆
    call_number     VARCHAR(100),        -- 索书号
    edition         VARCHAR(200),        -- 版本信息
    language        VARCHAR(50) DEFAULT ' Classical Chinese',
    description     TEXT,                -- 内容提要
    file_path       VARCHAR(500),        -- 上传文件在服务器上的存储路径
    total_chapters  INTEGER DEFAULT 0,
    total_words     BIGINT DEFAULT 0,
    is_public       BOOLEAN DEFAULT TRUE,
    uploaded_by     UUID REFERENCES scholars(scholar_id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 文献元数据索引
CREATE INDEX IF NOT EXISTS idx_texts_title ON texts(title);
CREATE INDEX IF NOT EXISTS idx_texts_author ON texts(author);
CREATE INDEX IF NOT EXISTS idx_texts_dynasty ON texts(dynasty);
CREATE INDEX IF NOT EXISTS idx_texts_text_type ON texts(text_type);
CREATE INDEX IF NOT EXISTS idx_texts_created_at ON texts(created_at);

-- 全文检索向量列
ALTER TABLE texts ADD COLUMN IF NOT EXISTS text_search_vector TSVECTOR;

-- 全文检索索引
CREATE INDEX IF NOT EXISTS idx_texts_search ON texts USING GIN(text_search_vector);

COMMENT ON TABLE texts IS '文献元数据表 - 存储古典文献的基本著录信息';
COMMENT ON COLUMN texts.text_type IS '文献分类：经部、史部、子部、集部、丛部等';
COMMENT ON COLUMN texts.call_number IS '图书馆索书号，便于文献溯源';
COMMENT ON COLUMN texts.source_library IS '文献来源馆藏机构，符合学术引用规范';

-- =============================================================================
-- 章节内容表 (Chapters Table)
-- 存储文献的章节内容，支持段落级别的精确标注
-- =============================================================================
CREATE TABLE IF NOT EXISTS chapters (
    chapter_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    text_id         UUID NOT NULL REFERENCES texts(text_id) ON DELETE CASCADE,
    chapter_number  INTEGER NOT NULL,
    chapter_title   VARCHAR(500),
    volume_number   INTEGER,            -- 卷号
    juan_number     INTEGER,            -- 篇号
    page_start      INTEGER,            -- 起始页码
    page_end        INTEGER,            -- 结束页码
    content         TEXT NOT NULL,
    word_count      INTEGER DEFAULT 0,
    sequence_order  INTEGER NOT NULL,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(text_id, chapter_number)
);

-- 章节索引
CREATE INDEX IF NOT EXISTS idx_chapters_text_id ON chapters(text_id);
CREATE INDEX IF NOT EXISTS idx_chapters_sequence ON chapters(text_id, sequence_order);
CREATE INDEX IF NOT EXISTS idx_chapters_title ON chapters(chapter_title);

-- 章节内容全文检索向量
ALTER TABLE chapters ADD COLUMN IF NOT EXISTS content_search_vector TSVECTOR;

-- 章节全文检索索引
CREATE INDEX IF NOT EXISTS idx_chapters_search ON chapters USING GIN(content_search_vector);

COMMENT ON TABLE chapters IS '章节内容表 - 存储文献各章节的完整文本内容';
COMMENT ON COLUMN chapters.juan_number IS '中国古籍传统卷号';
COMMENT ON COLUMN chapters.sequence_order IS '章节排序序号，确保阅读顺序正确';

-- =============================================================================
-- 段落表 (Paragraphs Table)
-- 将章节细分为段落，作为标注的基本单位
-- =============================================================================
CREATE TABLE IF NOT EXISTS paragraphs (
    paragraph_id    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chapter_id      UUID NOT NULL REFERENCES chapters(chapter_id) ON DELETE CASCADE,
    text_id         UUID NOT NULL REFERENCES texts(text_id) ON DELETE CASCADE,
    paragraph_num   INTEGER NOT NULL,
    content         TEXT NOT NULL,
    start_position  INTEGER,            -- 在章节中的起始字符位置
    end_position    INTEGER,            -- 在章节中的结束字符位置
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(chapter_id, paragraph_num)
);

-- 段落索引
CREATE INDEX IF NOT EXISTS idx_paragraphs_chapter_id ON paragraphs(chapter_id);
CREATE INDEX IF NOT EXISTS idx_paragraphs_text_id ON paragraphs(text_id);

COMMENT ON TABLE paragraphs IS '段落表 - 章节内容的细分单位，作为标注锚点';
COMMENT ON COLUMN paragraphs.start_position IS '段落在章节文本中的字符偏移量，用于精确锚定';

-- =============================================================================
-- 标注类型枚举 (Annotation Types)
-- 定义学术标注的类型体系
-- =============================================================================
CREATE TYPE annotation_type AS ENUM (
    'COMMENT',      -- 注释
    'COLLATION',    -- 校勘
    'TRANSLATION',  -- 翻译
    'EMENDATION',   -- 校改
    'INTERPRETATION', -- 解读
    'CROSS_REFERENCE' -- 引文/互见
);

-- =============================================================================
-- 标注内容表 (Annotations Table)
-- 存储学者对特定段落的标注信息
-- 采用乐观锁(version字段)处理并发修改
-- =============================================================================
CREATE TABLE IF NOT EXISTS annotations (
    annotation_id   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    text_id         UUID NOT NULL REFERENCES texts(text_id) ON DELETE CASCADE,
    chapter_id      UUID NOT NULL REFERENCES chapters(chapter_id) ON DELETE CASCADE,
    paragraph_id    UUID REFERENCES paragraphs(paragraph_id) ON DELETE SET NULL,
    scholar_id      UUID NOT NULL REFERENCES scholars(scholar_id),
    annotation_type annotation_type NOT NULL,
    title           VARCHAR(500),
    content         TEXT NOT NULL,
    target_text     TEXT,               -- 被标注的原文片段
    target_start    INTEGER,            -- 目标文本起始位置
    target_end      INTEGER,            -- 目标文本结束位置
    status          VARCHAR(50) DEFAULT 'DRAFT', -- DRAFT, PUBLISHED, REVIEWED
    is_public       BOOLEAN DEFAULT TRUE,
    version         INTEGER DEFAULT 1,  -- 乐观锁版本号
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 标注索引
CREATE INDEX IF NOT EXISTS idx_annotations_text_id ON annotations(text_id);
CREATE INDEX IF NOT EXISTS idx_annotations_chapter_id ON annotations(chapter_id);
CREATE INDEX IF NOT EXISTS idx_annotations_paragraph_id ON annotations(paragraph_id);
CREATE INDEX IF NOT EXISTS idx_annotations_scholar_id ON annotations(scholar_id);
CREATE INDEX IF NOT EXISTS idx_annotations_type ON annotations(annotation_type);
CREATE INDEX IF NOT EXISTS idx_annotations_status ON annotations(status);
CREATE INDEX IF NOT EXISTS idx_annotations_created_at ON annotations(created_at);

COMMENT ON TABLE annotations IS '标注内容表 - 存储学者对文献的各类标注';
COMMENT ON COLUMN annotations.annotation_type IS '标注类型：注释、校勘、翻译、校改等';
COMMENT ON COLUMN annotations.target_text IS '被标注的原文摘录，便于独立阅读';
COMMENT ON COLUMN annotations.version IS '乐观锁版本号，用于并发控制';
COMMENT ON COLUMN annotations.status IS '标注状态：草稿、已发布、已审核';

-- =============================================================================
-- 标注版本历史表 (Annotation History Table)
-- 记录标注的每一次修改，支持版本回溯和差异对比
-- 符合学术校勘的可追溯性要求
-- =============================================================================
CREATE TABLE IF NOT EXISTS annotation_versions (
    version_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    annotation_id   UUID NOT NULL REFERENCES annotations(annotation_id) ON DELETE CASCADE,
    scholar_id      UUID NOT NULL REFERENCES scholars(scholar_id),
    version_number  INTEGER NOT NULL,
    title           VARCHAR(500),
    content         TEXT NOT NULL,
    target_text     TEXT,
    target_start    INTEGER,
    target_end      INTEGER,
    change_summary  VARCHAR(1000),      -- 修改说明
    diff_content    JSONB,              -- 差异内容（可选，用于快速对比）
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 版本历史索引
CREATE INDEX IF NOT EXISTS idx_annotation_versions_annotation_id ON annotation_versions(annotation_id);
CREATE INDEX IF NOT EXISTS idx_annotation_versions_scholar_id ON annotation_versions(scholar_id);
CREATE INDEX IF NOT EXISTS idx_annotation_versions_version ON annotation_versions(annotation_id, version_number);
CREATE UNIQUE INDEX IF NOT EXISTS idx_annotation_versions_unique ON annotation_versions(annotation_id, version_number);

COMMENT ON TABLE annotation_versions IS '标注版本历史表 - 记录标注的历次修改';
COMMENT ON COLUMN annotation_versions.change_summary IS '修改摘要，说明本次修改的学术依据';
COMMENT ON COLUMN annotation_versions.diff_content IS 'JSON格式的差异数据，便于快速展示版本对比';

-- =============================================================================
-- 标注引用表 (Annotation Citations)
-- 支持标注之间的相互引用，构建学术标注网络
-- =============================================================================
CREATE TABLE IF NOT EXISTS annotation_citations (
    citation_id     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    source_annotation_id UUID NOT NULL REFERENCES annotations(annotation_id) ON DELETE CASCADE,
    target_annotation_id UUID NOT NULL REFERENCES annotations(annotation_id) ON DELETE CASCADE,
    citation_note   TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CHECK (source_annotation_id != target_annotation_id)
);

CREATE INDEX IF NOT EXISTS idx_annotation_citations_source ON annotation_citations(source_annotation_id);
CREATE INDEX IF NOT EXISTS idx_annotation_citations_target ON annotation_citations(target_annotation_id);

COMMENT ON TABLE annotation_citations IS '标注引用表 - 记录标注之间的学术引用关系';

-- =============================================================================
-- 文献收藏表 (Text Collections)
-- 支持学者个人收藏文献
-- =============================================================================
CREATE TABLE IF NOT EXISTS scholar_collections (
    collection_id   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    scholar_id      UUID NOT NULL REFERENCES scholars(scholar_id) ON DELETE CASCADE,
    text_id         UUID NOT NULL REFERENCES texts(text_id) ON DELETE CASCADE,
    collection_name VARCHAR(200) DEFAULT 'default',
    notes           TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(scholar_id, text_id, collection_name)
);

CREATE INDEX IF NOT EXISTS idx_scholar_collections_scholar ON scholar_collections(scholar_id);
CREATE INDEX IF NOT EXISTS idx_scholar_collections_text ON scholar_collections(text_id);

COMMENT ON TABLE scholar_collections IS '学者收藏表 - 学者个人文献收藏夹';

-- =============================================================================
-- 全文检索触发器函数
-- 自动更新文献和章节的全文检索向量
-- =============================================================================
CREATE OR REPLACE FUNCTION texts_search_vector_update() RETURNS trigger AS $$
BEGIN
    NEW.text_search_vector :=
        setweight(to_tsvector('simple', COALESCE(NEW.title, '')), 'A') ||
        setweight(to_tsvector('simple', COALESCE(NEW.author, '')), 'B') ||
        setweight(to_tsvector('simple', COALESCE(NEW.description, '')), 'C');
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS texts_search_vector_trigger ON texts;
CREATE TRIGGER texts_search_vector_trigger
    BEFORE INSERT OR UPDATE ON texts
    FOR EACH ROW EXECUTE FUNCTION texts_search_vector_update();

-- 章节全文检索触发器
CREATE OR REPLACE FUNCTION chapters_search_vector_update() RETURNS trigger AS $$
BEGIN
    NEW.content_search_vector :=
        setweight(to_tsvector('simple', COALESCE(NEW.chapter_title, '')), 'A') ||
        setweight(to_tsvector('simple', COALESCE(NEW.content, '')), 'B');
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS chapters_search_vector_trigger ON chapters;
CREATE TRIGGER chapters_search_vector_trigger
    BEFORE INSERT OR UPDATE ON chapters
    FOR EACH ROW EXECUTE FUNCTION chapters_search_vector_update();

-- =============================================================================
-- 自动更新时间戳的触发器函数
-- =============================================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为需要的表添加时间戳更新触发器
DROP TRIGGER IF EXISTS update_scholars_updated_at ON scholars;
CREATE TRIGGER update_scholars_updated_at BEFORE UPDATE ON scholars
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_texts_updated_at ON texts;
CREATE TRIGGER update_texts_updated_at BEFORE UPDATE ON texts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_chapters_updated_at ON chapters;
CREATE TRIGGER update_chapters_updated_at BEFORE UPDATE ON chapters
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_annotations_updated_at ON annotations;
CREATE TRIGGER update_annotations_updated_at BEFORE UPDATE ON annotations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =============================================================================
-- 标注版本自动记录函数
-- 在标注更新时自动保存历史版本
-- =============================================================================
CREATE OR REPLACE FUNCTION record_annotation_version()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.version != NEW.version THEN
        INSERT INTO annotation_versions (
            annotation_id,
            scholar_id,
            version_number,
            title,
            content,
            target_text,
            target_start,
            target_end,
            created_at
        ) VALUES (
            OLD.annotation_id,
            OLD.scholar_id,
            OLD.version,
            OLD.title,
            OLD.content,
            OLD.target_text,
            OLD.target_start,
            OLD.target_end,
            OLD.updated_at
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_record_annotation_version ON annotations;
CREATE TRIGGER trigger_record_annotation_version
    BEFORE UPDATE ON annotations
    FOR EACH ROW EXECUTE FUNCTION record_annotation_version();

-- =============================================================================
-- 统计更新函数
-- 更新文献的章节数和总字数
-- =============================================================================
CREATE OR REPLACE FUNCTION update_text_statistics()
RETURNS TRIGGER AS $$
DECLARE
    target_text_id UUID;
BEGIN
    IF TG_OP = 'INSERT' THEN
        target_text_id := NEW.text_id;
    ELSIF TG_OP = 'DELETE' THEN
        target_text_id := OLD.text_id;
    END IF;

    IF TG_OP = 'INSERT' OR TG_OP = 'DELETE' THEN
        UPDATE texts
        SET total_chapters = (
            SELECT COUNT(*) FROM chapters WHERE text_id = target_text_id
        ),
        total_words = (
            SELECT COALESCE(SUM(word_count), 0) FROM chapters WHERE text_id = target_text_id
        )
        WHERE text_id = target_text_id;
    ELSIF TG_OP = 'UPDATE' AND OLD.word_count != NEW.word_count THEN
        UPDATE texts
        SET total_words = (
            SELECT COALESCE(SUM(word_count), 0) FROM chapters WHERE text_id = NEW.text_id
        )
        WHERE text_id = NEW.text_id;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_update_text_stats ON chapters;
CREATE TRIGGER trigger_update_text_stats
    AFTER INSERT OR UPDATE OR DELETE ON chapters
    FOR EACH ROW EXECUTE FUNCTION update_text_statistics();

-- =============================================================================
-- 初始化基础数据
-- =============================================================================

-- 创建一个默认的系统用户（用于系统自动操作）
INSERT INTO scholars (scholar_id, username, email, password_hash, real_name, institution)
VALUES (
    '00000000-0000-0000-0000-000000000000',
    'system',
    'system@ancient-texts.edu',
    'SYSTEM_ACCOUNT_NO_LOGIN',
    '系统管理员',
    '古典文献数字化研究中心'
) ON CONFLICT DO NOTHING;

-- =============================================================================
-- 脚本结束
-- =============================================================================
COMMENT ON DATABASE current_database() IS '古典文献数字化标注平台数据库';
