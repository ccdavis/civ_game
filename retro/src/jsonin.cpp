// jsonin.cpp - JsonIn (see save.h): reads JSON from a file, one value at a time. Used by the
// JSON reader in dump.cpp; a program that keeps its saves in the binary format (savebin.cpp)
// and never reads JSON is linked without this file and dump.cpp.
#include "save.h"

void JsonIn::init(FILE *file) {
    f = file;
    err = "";
    c = fgetc(f);
}

void JsonIn::fail(Str msg) {
    if (err[0] == 0) err = msg;
}

void JsonIn::ws() {
    while (c == ' ' || c == '\t' || c == '\n' || c == '\r') c = fgetc(f);
}

bool JsonIn::eat(char ch) {
    if (!ok()) return false;
    ws();
    if (c != ch) return false;
    c = fgetc(f);
    return true;
}

void JsonIn::expect(char ch) {
    if (!eat(ch)) fail("the save file is damaged (unexpected character)");
}

LOCAL bool eatWord(JsonIn *in, const char *word) {
    // The first letter has been seen but not consumed.
    for (const char *p = word; *p; p++) {
        if (in->c != *p) {
            in->fail("the save file is damaged (bad word)");
            return false;
        }
        in->c = fgetc(in->f);
    }
    return true;
}

bool JsonIn::readNull() {
    if (!ok()) return false;
    ws();
    if (c != 'n') return false;
    return eatWord(this, "null");
}

LOCAL int hexVal(int ch) {
    if (ch >= '0' && ch <= '9') return ch - '0';
    if (ch >= 'a' && ch <= 'f') return ch - 'a' + 10;
    if (ch >= 'A' && ch <= 'F') return ch - 'A' + 10;
    return -1;
}

void JsonIn::readString(char *buf, int cap) {
    int n = 0;
    buf[0] = 0;
    if (!ok()) return;
    ws();
    if (c != '"') {
        fail("the save file is damaged (a string was expected)");
        return;
    }
    c = fgetc(f);
    while (c != '"') {
        if (c == EOF) {
            fail("the save file ends too soon");
            return;
        }
        long ch = c;
        if (c == '\\') {
            c = fgetc(f);
            switch (c) {
            case 'n': ch = '\n'; break;
            case 't': ch = '\t'; break;
            case 'r': ch = '\r'; break;
            case 'b': ch = '\b'; break;
            case 'f': ch = '\f'; break;
            case 'u': {
                ch = 0;
                for (int i = 0; i < 4; i++) {
                    c = fgetc(f);
                    int h = hexVal(c);
                    if (h < 0) {
                        fail("the save file is damaged (bad escape)");
                        return;
                    }
                    ch = ch * 16 + h;
                }
                break;
            }
            default: ch = c; break; // \" \\ \/
            }
        }
        c = fgetc(f);
        // Store as UTF-8.
        if (ch < 0x80) {
            if (n < cap - 1) buf[n++] = (char)ch;
        } else if (ch < 0x800) {
            if (n < cap - 2) {
                buf[n++] = (char)(0xC0 | (ch >> 6));
                buf[n++] = (char)(0x80 | (ch & 0x3F));
            }
        } else {
            if (n < cap - 3) {
                buf[n++] = (char)(0xE0 | (ch >> 12));
                buf[n++] = (char)(0x80 | ((ch >> 6) & 0x3F));
                buf[n++] = (char)(0x80 | (ch & 0x3F));
            }
        }
    }
    c = fgetc(f);
    buf[n] = 0;
}

LOCAL int readNumberText(JsonIn *in, char *buf, int cap) {
    int n = 0;
    in->ws();
    while ((in->c >= '0' && in->c <= '9') || in->c == '-' || in->c == '+' || in->c == '.' || in->c == 'e' || in->c == 'E') {
        if (n < cap - 1) buf[n++] = (char)in->c;
        in->c = fgetc(in->f);
    }
    buf[n] = 0;
    if (n == 0) in->fail("the save file is damaged (a number was expected)");
    return n;
}

real JsonIn::readNumber() {
    if (!ok()) return 0;
    char buf[48];
    readNumberText(this, buf, sizeof buf);
    return strtod(buf, 0);
}

i64 JsonIn::readInt64() {
    if (!ok()) return 0;
    char buf[48];
    readNumberText(this, buf, sizeof buf);
    const char *p = buf;
    bool neg = false;
    if (*p == '-') {
        neg = true;
        p++;
    }
    i64 v = 0;
    for (; *p >= '0' && *p <= '9'; p++) v = v * 10 + (*p - '0');
    return neg ? -v : v;
}

bool JsonIn::readBool() {
    if (!ok()) return false;
    ws();
    if (c == 't') {
        eatWord(this, "true");
        return true;
    }
    if (c == 'f') {
        eatWord(this, "false");
        return false;
    }
    fail("the save file is damaged (true or false was expected)");
    return false;
}

void JsonIn::skipValue() {
    static char scratch[64];
    if (!ok()) return;
    ws();
    if (c == '"') {
        readString(scratch, sizeof scratch);
    } else if (c == '{') {
        c = fgetc(f);
        if (eat('}')) return;
        do {
            readString(scratch, sizeof scratch);
            expect(':');
            skipValue();
        } while (ok() && eat(','));
        expect('}');
    } else if (c == '[') {
        c = fgetc(f);
        if (eat(']')) return;
        do {
            skipValue();
        } while (ok() && eat(','));
        expect(']');
    } else if (c == 't' || c == 'f') {
        readBool();
    } else if (c == 'n') {
        eatWord(this, "null");
    } else {
        readNumber();
    }
}
