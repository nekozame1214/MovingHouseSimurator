// Package pricingconfig は料金試算に使う設定値（基本料金・係数・レンジ等）を
// 一元管理する。マジックナンバーをcalc/apiパッケージに散らさないための唯一の
// 情報源であり、このパッケージ自身は計算式やビジネスロジックを持たない。
//
// 「分岐で確定する値」（固定額・固定倍率）と「自然変動」（レンジ）が混在する
// テーブルは、いずれも YenRange / RateRange で統一的に表現する。固定値は
// FixedYen / FixedRate でレンジ幅ゼロとして表す。
package pricingconfig
