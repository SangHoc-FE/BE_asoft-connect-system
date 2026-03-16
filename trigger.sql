-- ============================================
-- Trigger để tự động insert vào TRANSACTION_LOG
-- khi có transaction mới trong FGW_TRANSACTION
-- Tối ưu: Gộp INSERT, UPDATE, DELETE vào 1 trigger duy nhất
-- ============================================

CREATE OR REPLACE TRIGGER MES_WMS.TRG_FGW_TRANSACTION_LOG
AFTER INSERT OR UPDATE OR DELETE ON MES_WMS.FGW_TRANSACTION
FOR EACH ROW
DECLARE
    v_action VARCHAR2(50);
BEGIN
    -- Xác định action
    IF INSERTING THEN
        v_action := 'CREATE';
    ELSIF UPDATING THEN
        v_action := 'UPDATE';
    ELSIF DELETING THEN
        v_action := 'DELETE';
    END IF;

    -- Insert vào TRANSACTION_LOG (cùng transaction chính)
    INSERT INTO MES_WMS.TRANSACTION_LOG (
        TRANSACTION_ID,
        TRANS_CODE,
        ACTION,
        CONTENT,
        STATUS,
        CREATED_AT
    ) VALUES (
        NVL(:NEW.TRANS_ID, :OLD.TRANS_ID),
        NVL(:NEW.TRANS_CODE, :OLD.TRANS_CODE),
        v_action,
        NULL,
        'PENDING',
        SYSTIMESTAMP
    );
END;
/

-- ============================================
-- Enable triggers
-- ============================================

ALTER TRIGGER MES_WMS.TRG_FGW_TRANSACTION_LOG ENABLE;
ALTER TRIGGER MES_WMS.TRG_FGW_TRANSACTION_LOG_DEL ENABLE;

-- ============================================
-- Test triggers
-- ============================================

-- Test INSERT
-- INSERT INTO MES_WMS.FGW_TRANSACTION (
--     TRANS_ID, TRANS_CODE, TRANS_DATE, PRODUCT_ID, QTY_CARTON, QTY_SHEET
-- ) VALUES (
--     'TEST-001', 'INBOUND', TO_CHAR(SYSDATE, 'YYYY-MM-DD'), 'PROD-001', '10', '100'
-- );
-- COMMIT;

-- Kiểm tra TRANSACTION_LOG
-- SELECT * FROM MES_WMS.TRANSACTION_LOG WHERE TRANSACTION_ID = 'TEST-001';

-- ============================================
-- Drop triggers (nếu cần)
-- ============================================

-- DROP TRIGGER MES_WMS.TRG_FGW_TRANSACTION_LOG;
-- DROP TRIGGER MES_WMS.TRG_FGW_TRANSACTION_LOG_DEL;


-- TRIGGER KOUBAI KOD011 (KHÔNG PHỤ THUỘC BẢNG PHỤ)
CREATE OR REPLACE TRIGGER TEST.TRG_KOD011_TRANS_LOG
    BEFORE INSERT OR UPDATE ON TEST.KOD011
    FOR EACH ROW
DECLARE
    v_trans_id       VARCHAR2(50);
    v_should_log     BOOLEAN := FALSE;
    v_action_log     VARCHAR2(20);
    v_content_json   VARCHAR2(100);
BEGIN
    -- 1. Xác định Action cho Log
    IF INSERTING THEN
        IF :NEW.KOD01117 = '1' THEN  -- Đã xuất kho
            v_action_log := 'INSERT';
            v_should_log := TRUE;
        END IF;
    ELSIF UPDATING THEN
        IF :NEW.KOD01117 = '1' THEN  -- Ghi nhận xuất hoặc cập nhật phiếu đã xuất
            v_action_log := 'UPDATE';
            v_should_log := TRUE;
        ELSIF :NEW.KOD01117 = '0' AND :OLD.KOD01117 = '1' THEN -- Huỷ xuất
            v_action_log := 'DELETE';
            v_should_log := TRUE;
        END IF;
    END IF;

    -- 2. Xử lý logic ghi log
    IF v_should_log THEN
        -- Sinh Trans_Id (luôn sinh từ KOD001, không phụ thuộc bảng khác)
        SELECT 
            CASE
                WHEN k01.KOD00114 = '1' THEN 'XA' || k01.KOD00142 || '1' || TO_CHAR(:NEW.KOD01192, 'YYMMDD') || LPAD(:NEW.KOD01159, 5, '0') || '00'
                WHEN k01.KOD00114 = '2' THEN 'XB' || k01.KOD00142 || '1' || TO_CHAR(:NEW.KOD01192, 'YYMMDD') || LPAD(:NEW.KOD01159, 5, '0') || '00'
                WHEN k01.KOD00114 = '3' THEN 'XC' || k01.KOD00142 || '1' || TO_CHAR(:NEW.KOD01192, 'YYMMDD') || LPAD(:NEW.KOD01159, 5, '0') || '00'
                WHEN k01.KOD00114 IN ('4', '5', '6', '7') THEN 'XD' || k01.KOD00142 || '1' || TO_CHAR(:NEW.KOD01192, 'YYMMDD') || LPAD(:NEW.KOD01159, 5, '0') || '00'
                ELSE 'XK_' || :NEW.KOD01101
            END
        INTO v_trans_id
        FROM TEST.KOD001 k01
        WHERE k01.KOD00101 = :NEW.KOD01101;

        IF v_trans_id IS NOT NULL THEN
            -- Sinh chuỗi JSON Content (Month/Year/User)
            v_content_json := '{"tranMonth":' || TO_CHAR(:NEW.KOD01192, 'FMMM') || 
                              ',"tranYear":'  || TO_CHAR(:NEW.KOD01192, 'FMYYYY') || 
                              ',"userID":"'   || :NEW.KOD01113 || '"}';

            -- Ghi vào bảng LOG
            INSERT INTO TEST.KOD_TRANSACTION_LOG (
                TRANSACTION_ID,
                TRANS_CODE,
                ACTION,
                STATUS,
                CREATED_AT,
                CONTENT,
                SYSTEM
            ) VALUES (
                v_trans_id,
                '002',       -- Code cho Export
                v_action_log,
                'PENDING',   -- Luôn để PENDING cho INSERT/UPDATE/DELETE
                SYSTIMESTAMP,
                v_content_json,
                'KOUBAI'
            );
        END IF;
    END IF;

EXCEPTION
    WHEN OTHERS THEN
        RAISE;
END;
/