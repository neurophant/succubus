<?php
// SPDX-License-Identifier: MIT

namespace App\EventListener;

use App\Controller\CatalogController;
use Symfony\Component\EventDispatcher\Attribute\AsEventListener;
use Symfony\Component\HttpKernel\Event\ResponseEvent;
use Symfony\Component\HttpKernel\KernelEvents;

/*
| Every answer is written to the standard output as one line of JSON, with the event of depth the
| controller left in the attributes of the request and the flag of the event.
*/
#[AsEventListener(event: KernelEvents::RESPONSE)]
final class Journal
{
    public function __invoke(ResponseEvent $event): void
    {
        if (!$event->isMainRequest()) {
            return;
        }
        $request = $event->getRequest();
        $headers = [];
        foreach ($request->headers->all() as $name => $values) {
            $headers[] = [$name, implode(', ', $values)];
        }
        $depth = $request->attributes->get(CatalogController::EVENT);
        $record = [
            'at' => (new \DateTimeImmutable('now', new \DateTimeZone('UTC')))->format('Y-m-d\TH:i:s.v\Z'),
            'method' => $request->getMethod(),
            'path' => $request->getPathInfo(),
            'query' => $request->getQueryString() ?? '',
            'headers' => $headers,
            'body' => $request->getContent(),
            'status' => $event->getResponse()->getStatusCode(),
            'event' => $depth,
            'flag' => $depth === 'flag',
        ];
        file_put_contents('php://stdout', json_encode($record, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)."\n");
    }
}
