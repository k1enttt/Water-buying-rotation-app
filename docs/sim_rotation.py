"""
Mo phong thuat toan "xoay vong + bu tru" cho app quan ly mua nuoc.

Nguyen ly:
- So cai luot (turn ledger) chi ghi them (append-only), khong bao gio sua.
- Don vi: mili-luot (1 luot = 1000) de tranh troi so thuc.
- Moi lan mua qty binh:
    * nguoi duoc tinh cong (credited_to) : +1000 * qty
    * moi thanh vien dang "uong nuoc" luc do: -(1000*qty)/n  (chia deu, phan du
      duoc phat cho nguoi co balance thap nhat de tong luon = 0)
- balance(m) = tong delta cua m.  balance < 0 => dang no luot.
- Nguoi tiep theo = nguoi "san sang mua" co balance thap nhat,
  hoa thi ai mua gan nhat lau nhat, hoa nua thi theo thu tu vong.
"""

from dataclasses import dataclass, field
from typing import Optional
import itertools

# 720720 = BCNN(1..16) -> chia het cho moi so thanh vien tu 1 den 16
# => khong bao gio co so du khi chia deu nghia vu. Phong > 16 nguoi moi
#    can toi co che phat phan du (hiem, van co fallback ben duoi).
UNIT = 720720


@dataclass
class Member:
    id: str
    name: str
    order: int          # thu tu vong co dinh
    present: bool = True        # co mat trong phong (con uong nuoc)
    can_buy: bool = True        # co the di mua duoc
    joined_seq: int = 0
    left: bool = False


@dataclass
class Entry:
    member_id: str
    delta: int
    reason: str
    seq: int


class Room:
    def __init__(self, members):
        self.members = {m.id: m for m in members}
        self.ledger: list[Entry] = []
        self.last_bought_seq: dict[str, int] = {}
        self.seq = 0

    # ---------- truy van ----------
    def balance(self, mid: str) -> int:
        return sum(e.delta for e in self.ledger if e.member_id == mid)

    def drinkers(self):
        return [m for m in self.members.values() if m.present and not m.left]

    def candidates(self):
        return [m for m in self.drinkers() if m.can_buy]

    def next_buyer(self) -> Optional[Member]:
        c = self.candidates()
        if not c:
            return None
        return sorted(
            c,
            key=lambda m: (
                self.balance(m.id),
                self.last_bought_seq.get(m.id, -1),
                m.order,
            ),
        )[0]

    def queue(self, k=3):
        """Du doan k nguoi tiep theo bang cach mo phong tren ban sao."""
        import copy
        ghost = copy.deepcopy(self)
        out = []
        for _ in range(k):
            n = ghost.next_buyer()
            if not n:
                break
            out.append(n.name)
            ghost.record_purchase(n.id, silent=True)
        return out

    # ---------- ghi nhan ----------
    def record_purchase(self, credited_to, qty=1, silent=False, physical_buyer=None):
        self.seq += 1
        s = self.seq
        total = UNIT * qty

        credited = credited_to if isinstance(credited_to, list) else [credited_to]
        # chia cong deu cho cac nguoi mua chung
        share = total // len(credited)
        rem = total - share * len(credited)
        for i, mid in enumerate(credited):
            d = share + (1 if i < rem else 0)
            self.ledger.append(Entry(mid, d, "contribution", s))
            self.last_bought_seq[mid] = s

        # tru nghia vu cho nguoi dang uong
        ds = self.drinkers()
        n = len(ds)
        if n:
            per = total // n
            rem = total - per * n
            # phan du danh cho nguoi dang no nhieu nhat (balance thap nhat)
            ranked = sorted(ds, key=lambda m: (self.balance(m.id), m.order))
            for i, m in enumerate(ranked):
                extra = 1 if i < rem else 0
                self.ledger.append(Entry(m.id, -(per + extra), "consumption", s))

        if not silent:
            who = "+".join(self.members[m].name for m in credited)
            phys = f" (nguoi di mua: {self.members[physical_buyer].name})" if physical_buyer else ""
            print(f"  #{s}: {who} mua {qty} binh{phys}")

    def void_purchase(self, seq: int):
        """Huy 1 lan mua: ghi them cac but toan nghich dao, khong xoa gi ca."""
        self.seq += 1
        s = self.seq
        for e in [e for e in self.ledger if e.seq == seq and e.reason in ("contribution", "consumption")]:
            self.ledger.append(Entry(e.member_id, -e.delta, f"void:{seq}", s))
        # tinh lai last_bought
        self.last_bought_seq = {}
        voided = {int(e.reason.split(":")[1]) for e in self.ledger
                  if e.reason.startswith("void:")}
        for e in self.ledger:
            if e.reason == "contribution" and e.seq not in voided:
                self.last_bought_seq[e.member_id] = e.seq
        print(f"  #{s}: HUY lan mua #{seq}")

    def adjust(self, mid, luot, reason):
        self.seq += 1
        self.ledger.append(Entry(mid, int(UNIT * luot), reason, self.seq))
        print(f"  #{self.seq}: dieu chinh {self.members[mid].name} {luot:+g} luot ({reason})")

    def show(self):
        print("  " + " | ".join(
            f"{m.name}:{self.balance(m.id)/UNIT:+.2f}"
            + ("(nghi)" if not m.present else "")
            + ("(ban)" if m.present and not m.can_buy else "")
            + ("(roi)" if m.left else "")
            for m in self.members.values()))
        tong = sum(e.delta for e in self.ledger)
        assert tong == 0, f"TONG SO DU KHAC 0: {tong}"
        nxt = self.next_buyer()
        print(f"  -> Den luot: {nxt.name if nxt else 'KHONG AI'} | Hang cho: {' -> '.join(self.queue(4))}")
        print()


def hr(t):
    print("=" * 62)
    print(t)
    print("=" * 62)


# ============================================================
hr("KICH BAN 1: vong co ban 3 nguoi A-B-C")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
print("Trang thai ban dau:"); r.show()
for i in range(6):
    nb = r.next_buyer()
    r.record_purchase(nb.id)
    r.show()

# ============================================================
hr("KICH BAN 2: mua ho co ghi no (dung vi du trong chat)")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
print("Binh 1 - dung luot An:"); r.record_purchase("a"); r.show()
print("Binh 2 - den luot Binh nhung Binh di thuc tap, Cuong mua ho (ghi no):")
r.record_purchase("c"); r.show()
print("Binh 3 - he thong day Binh len tra no:")
r.record_purchase(r.next_buyer().id); r.show()
print("Binh 4:"); r.record_purchase(r.next_buyer().id); r.show()

# ============================================================
hr("KICH BAN 3: mua ho kieu 'nho di mua' (luot van tinh cho nguoi nho)")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
r.record_purchase("a"); r.show()
print("Den luot Binh, Binh ban nen nho Cuong di mua nhung luot tinh cho Binh:")
r.record_purchase("b", physical_buyer="c"); r.show()

# ============================================================
hr("KICH BAN 4: vang mat dai ngay (nghi he) - khong uong, khong bi tru")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
for _ in range(3):
    r.record_purchase(r.next_buyer().id)
r.show()
print("Binh ve que 1 thang -> tam nghi (khong uong nuoc o phong):")
r.members["b"].present = False
for _ in range(4):
    r.record_purchase(r.next_buyer().id)
r.show()
print("Binh quay lai:")
r.members["b"].present = True
r.show()

# ============================================================
hr("KICH BAN 5: co mat nhung ban, khong di mua duoc (van tinh tieu thu)")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
r.record_purchase("a"); r.show()
print("Den luot Binh nhung Binh om, danh dau 'khong the di mua' -> Cuong mua:")
r.members["b"].can_buy = False
r.record_purchase(r.next_buyer().id); r.show()
print("Binh khoe lai -> he thong tu day Binh len dau hang cho:")
r.members["b"].can_buy = True
r.show()

# ============================================================
hr("KICH BAN 6: thanh vien moi vao giua chung")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
for _ in range(6):
    r.record_purchase(r.next_buyer().id)
r.show()
print("Dung them vao phong:")
D = Member("d", "Dung", 4, joined_seq=r.seq)
r.members["d"] = D
r.show()
for _ in range(4):
    r.record_purchase(r.next_buyer().id)
r.show()

# ============================================================
hr("KICH BAN 7: thanh vien roi phong khi dang no luot")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
r.record_purchase("a"); r.record_purchase("a"); r.record_purchase("c"); r.show()
print("Binh chuyen phong khi dang no:")
bal = r.balance("b")
r.members["b"].left = True
r.adjust("b", -bal / UNIT, "xoa no khi roi phong")
# no cua Binh duoc chia deu cho nguoi con lai (chinh sach 'ganh chung')
con_lai = [m for m in r.members.values() if not m.left]
for m in con_lai:
    r.adjust(m.id, (bal / UNIT) / len(con_lai), "ganh phan cua nguoi da roi")
r.show()

# ============================================================
hr("KICH BAN 8: mua chung 2 nguoi + mua 2 binh mot lan + huy nham")
A = Member("a", "An", 1); B = Member("b", "Binh", 2); C = Member("c", "Cuong", 3)
r = Room([A, B, C])
print("An va Binh cung nhau khiêng 1 binh -> moi nguoi 0.5 luot:")
r.record_purchase(["a", "b"]); r.show()
print("Cuong mua lien 2 binh (1 dung + 1 du tru):")
r.record_purchase("c", qty=2); r.show()
print("Ghi nham, huy lan mua so 2:")
r.void_purchase(2); r.show()

# ============================================================
hr("KICH BAN 9: 4 nguoi, 40 binh - kiem tra hoi tu va khong troi so")
ms = [Member(chr(97 + i), f"N{i+1}", i + 1) for i in range(4)]
r = Room(ms)
for _ in range(40):
    r.record_purchase(r.next_buyer().id, silent=True)
dem = {m.id: sum(1 for e in r.ledger if e.member_id == m.id and e.reason == "contribution") for m in ms}
print("  So binh moi nguoi da mua:", {r.members[k].name: v for k, v in dem.items()})
print("  So du cuoi:", {m.name: r.balance(m.id) / UNIT for m in ms})
print("  Tong so du (phai = 0):", sum(e.delta for e in r.ledger))
assert max(dem.values()) - min(dem.values()) <= 1, "Chenh lech qua 1 binh!"
print("  OK: chenh lech giua nguoi mua nhieu nhat va it nhat <= 1 binh")
print()

hr("TAT CA KICH BAN CHAY XONG - so du luon can bang ve 0")
