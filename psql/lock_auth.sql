CREATE OR REPLACE FUNCTION validar_limite_usuarios()
RETURNS TRIGGER AS $$
DECLARE
    total_auths INT;
    total_users INT;
BEGIN
    SELECT COUNT(*) INTO total_auths FROM auths;
    SELECT COUNT(*) INTO total_users FROM users;

    IF total_auths >= 1 OR total_users>=1 THEN
        RAISE EXCEPTION 'No se pueden registrar más usuarios: límite alcanzado o registro cerrado.';
    END IF;
    RETURN NEW;
END;

CREATE TRIGGER trigger_limite_usuarios
BEFORE INSERT ON usuarios
FOR EACH ROW
EXECUTE FUNCTION validar_limite_usuarios();
