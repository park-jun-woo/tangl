//ff:func feature=tangl type=util control=sequence
//ff:what shopTree — test fixture: package shop (an English and a Korean document using each other's cases) referring to package bank
package tango

// shopTree returns the documents of two TANGL packages, as writeTree takes
// them: shop/order.md (English) checks the Korean shop/payment.md's case and,
// through See `bank` from `../bank`, bank/account.md's case; shop/payment.md
// conditions its endpoint on order.md's case. No document has a See to a Go
// package, so the tree generates once a go.mod sits above it.
func shopTree() map[string]string {
	return map[string]string{
		"shop/order.md": "# Orders\n\n" +
			"## tangl:Subject\n- this document is `order` of `shop`\n\n" +
			"## tangl:See\n- see `bank` from `../bank`\n\n" +
			"## tangl:Cases\n" +
			"- in case of `can order`\n" +
			"  1. `solvent` is a general rule checking `bank`.`solvent`\n" +
			"  2. `paid` is a general rule checking `결제 가능`\n\n" +
			"## tangl:Provides\n" +
			"- provides `place order`\n" +
			"  1. do `reserve` when `can order`\n",
		"shop/payment.md": "# 결제\n\n" +
			"## tangl:주제\n- 이 문서는 `shop` 의 `payment` 이다\n\n" +
			"## tangl:규칙\n- `amount` 가 100 보다 작으면 `소액` 이다\n\n" +
			"## tangl:사안\n" +
			"- `결제 가능` 의 경우에\n" +
			"  1. `소액` 은 일반 규칙이다\n\n" +
			"## tangl:업무\n" +
			"- `결제` 를 한다면\n" +
			"  1. `can order` 면 `charge` 한다\n",
		"bank/account.md": "# Account\n\n" +
			"## tangl:Subject\n- this document is `account` of `bank`\n\n" +
			"## tangl:Rules\n- `funded` when `balance` is greater than 0\n\n" +
			"## tangl:Cases\n" +
			"- in case of `solvent`\n" +
			"  1. `funded` is a general rule\n",
	}
}
